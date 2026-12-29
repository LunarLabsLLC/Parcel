package filesystem

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	objectsDir   = "objects"
	multipartDir = "multipart"
	tempDir      = "tmp"
	endedSuffix  = ".ended"

	raceAttempts   = 10
	abandonedAfter = 24 * time.Hour
)

var uploadIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)

type Driver struct {
	root *os.Root
}

var _ storage.Driver = (*Driver)(nil)

func New(dir string) (*Driver, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open storage directory: %w", err)
	}
	for _, sub := range []string{objectsDir, multipartDir, tempDir} {
		if err := root.MkdirAll(sub, 0o750); err != nil {
			return nil, errors.Join(fmt.Errorf("prepare storage directory: %w", err), root.Close())
		}
	}
	d := &Driver{root: root}
	if err := d.Check(context.Background()); err != nil {
		return nil, errors.Join(err, root.Close())
	}
	_ = d.deleteTemporary(0)
	return d, nil
}

func (d *Driver) Close() error {
	return d.root.Close()
}

func (d *Driver) Put(ctx context.Context, key string, r io.Reader) (storage.Written, error) {
	if err := storage.ValidateKey(key); err != nil {
		return storage.Written{}, err
	}
	return d.writeObject(key, func(w io.Writer) (storage.Written, error) {
		return storage.CopyHashed(ctx, w, r)
	})
}

func (d *Driver) Open(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	if err := errors.Join(ctx.Err(), storage.ValidateKey(key)); err != nil {
		return nil, err
	}
	f, err := d.openToRead(path.Join(objectsDir, key))
	if err != nil {
		return nil, translate(err)
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	if length == storage.ToEnd {
		info, err := f.Stat()
		if err != nil {
			return nil, errors.Join(err, f.Close())
		}
		length = info.Size() - offset
	}
	return &storedObject{file: f, left: length}, nil
}

type storedObject struct {
	file *os.File
	left int64
}

func (o *storedObject) Read(p []byte) (int, error) {
	if o.left <= 0 {
		return 0, io.EOF
	}
	n, err := o.file.Read(p[:min(int64(len(p)), o.left)])
	o.left -= int64(n)
	if err == io.EOF {
		if stat, failed := statOf(o.file); failed == nil && stat.Nlink == 0 {
			return n, storage.ErrGone
		}
	}
	return n, err
}

func (o *storedObject) Close() error {
	return o.file.Close()
}

func (d *Driver) openToRead(name string) (*os.File, error) {
	for range raceAttempts {
		f, err := d.root.Open(name)
		if err != nil {
			return nil, err
		}
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH)
		stat, failed := statOf(f)
		if err = errors.Join(err, failed); err == nil && stat.Nlink > 0 {
			return f, nil
		}
		if err = errors.Join(err, f.Close()); err != nil {
			return nil, fmt.Errorf("lock stored object: %w", err)
		}
	}
	return nil, fs.ErrNotExist
}

func statOf(f *os.File) (stat syscall.Stat_t, err error) {
	err = syscall.Fstat(int(f.Fd()), &stat)
	return stat, err
}

func (d *Driver) Size(ctx context.Context, key string) (int64, error) {
	if err := errors.Join(ctx.Err(), storage.ValidateKey(key)); err != nil {
		return 0, err
	}
	info, err := d.root.Stat(path.Join(objectsDir, key))
	if err != nil {
		return 0, translate(err)
	}
	if !info.Mode().IsRegular() {
		return 0, storage.ErrNotFound
	}
	return info.Size(), nil
}

func (d *Driver) Delete(ctx context.Context, key string, cutReaders bool) error {
	if err := errors.Join(ctx.Err(), storage.ValidateKey(key)); err != nil {
		return err
	}
	name := path.Join(objectsDir, key)
	f, err := d.root.OpenFile(name, os.O_RDWR, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open stored object to delete it: %w", err)
	}
	defer f.Close()
	locked := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if !cutReaders && errors.Is(locked, syscall.EWOULDBLOCK) {
		return storage.ErrInUse
	}
	if !cutReaders && locked != nil {
		return fmt.Errorf("lock stored object: %w", locked)
	}
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete stored object: %w", err)
	}
	if locked == nil {
		return nil
	}
	if err := cut(f); err != nil {
		return fmt.Errorf("cut stored object: %w", err)
	}
	return nil
}

func cut(f *os.File) error {
	stat, err := statOf(f)
	if err != nil || stat.Nlink > 0 {
		return err
	}
	return f.Truncate(0)
}

func (d *Driver) CreateMultipart(ctx context.Context, key string) (string, error) {
	if err := errors.Join(ctx.Err(), storage.ValidateKey(key)); err != nil {
		return "", err
	}
	id := rand.Text()
	if err := d.root.Mkdir(path.Join(multipartDir, id), 0o750); err != nil {
		return "", translate(err)
	}
	return id, d.syncDir(multipartDir)
}

func (d *Driver) PutPart(ctx context.Context, _, uploadID string, number int, r io.Reader) (storage.Part, storage.Written, error) {
	if !uploadIDPattern.MatchString(uploadID) || number < 1 {
		return storage.Part{}, storage.Written{}, storage.ErrInvalidUpload
	}
	if _, err := d.root.Stat(path.Join(multipartDir, uploadID)); err != nil {
		return storage.Part{}, storage.Written{}, storage.ErrInvalidUpload
	}
	part := storage.Part{Number: number, ETag: rand.Text()}
	written, err := d.writeAtomic(partPath(uploadID, part), func(w io.Writer) (storage.Written, error) {
		return storage.CopyHashed(ctx, w, r)
	})
	if errors.Is(err, storage.ErrNotFound) {
		err = storage.ErrInvalidUpload
	}
	return part, written, err
}

func (d *Driver) DeletePart(ctx context.Context, _, uploadID string, part storage.Part) error {
	if err := errors.Join(ctx.Err(), checkPart(uploadID, part)); err != nil {
		return err
	}
	if err := d.root.Remove(partPath(uploadID, part)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete part: %w", err)
	}
	return nil
}

func (d *Driver) CompleteMultipart(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	if err := storage.ValidateKey(key); err != nil {
		return err
	}
	release, err := d.claim(uploadID)
	if err != nil {
		return err
	}
	defer release()
	_, err = d.Size(ctx, key)
	if err == nil {
		return errors.Join(storage.ErrInvalidUpload, d.dropParts(uploadID))
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return err
	}
	_, err = d.writeObject(key, func(w io.Writer) (storage.Written, error) {
		for _, part := range parts {
			if err := d.appendPart(ctx, w, uploadID, part); err != nil {
				return storage.Written{}, err
			}
		}
		return storage.Written{}, nil
	})
	if err != nil {
		return err
	}
	if err := d.endUpload(uploadID); err != nil {
		return err
	}
	_ = d.removeEnded(uploadID)
	return nil
}

func (d *Driver) AbortMultipart(_ context.Context, _, uploadID string) error {
	release, err := d.claim(uploadID)
	if errors.Is(err, fs.ErrNotExist) {
		return d.dropParts(uploadID)
	}
	if err != nil {
		return err
	}
	defer release()
	return d.dropParts(uploadID)
}

func (d *Driver) dropParts(uploadID string) error {
	if err := d.endUpload(uploadID); err != nil {
		return err
	}
	return d.removeEnded(uploadID)
}

func (d *Driver) endUpload(uploadID string) error {
	uploadDir := path.Join(multipartDir, uploadID)
	if err := d.root.Rename(uploadDir, uploadDir+endedSuffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("end upload: %w", err)
	}
	return nil
}

func (d *Driver) removeEnded(uploadID string) (err error) {
	for range raceAttempts {
		if err = d.root.RemoveAll(path.Join(multipartDir, uploadID+endedSuffix)); !errors.Is(err, syscall.ENOTEMPTY) {
			return err
		}
	}
	return err
}

func (d *Driver) claim(uploadID string) (release func(), err error) {
	if !uploadIDPattern.MatchString(uploadID) {
		return nil, storage.ErrInvalidUpload
	}
	f, err := d.root.OpenFile(path.Join(multipartDir, uploadID, "lock"), os.O_CREATE|os.O_RDWR, 0o640)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", storage.ErrInvalidUpload, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("%w: another request is completing it: %w", storage.ErrInvalidUpload, err)
	}
	return func() { f.Close() }, nil
}

func (d *Driver) DeleteTemporary(context.Context) error {
	return d.deleteTemporary(abandonedAfter)
}

func (d *Driver) deleteTemporary(idle time.Duration) error {
	entries, err := fs.ReadDir(d.root.FS(), tempDir)
	if err != nil {
		return fmt.Errorf("list temporary files: %w", err)
	}
	for _, entry := range entries {
		err = errors.Join(err, d.deleteAbandoned(path.Join(tempDir, entry.Name()), idle))
	}
	return err
}

func (d *Driver) deleteAbandoned(name string, idle time.Duration) error {
	f, err := d.root.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open temporary file: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("look at temporary file: %w", err)
	}
	if time.Since(info.ModTime()) < idle || syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return nil
	}
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("delete temporary file: %w", err)
	}
	return nil
}

func (d *Driver) Check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name := path.Join(tempDir, "check-"+rand.Text())
	if err := d.root.WriteFile(name, []byte("ok"), 0o600); err != nil {
		return fmt.Errorf("storage directory is not writable: %w", translate(err))
	}
	if err := d.root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("storage directory is not writable: %w", err)
	}
	return nil
}

func (d *Driver) appendPart(ctx context.Context, w io.Writer, uploadID string, part storage.Part) error {
	if err := errors.Join(ctx.Err(), checkPart(uploadID, part)); err != nil {
		return err
	}
	f, err := d.root.Open(partPath(uploadID, part))
	if err != nil {
		return storage.ErrInvalidUpload
	}
	defer f.Close()
	_, err = io.Copy(w, f)
	return err
}

func (d *Driver) writeObject(key string, write func(io.Writer) (storage.Written, error)) (storage.Written, error) {
	name := path.Join(objectsDir, key)
	if err := d.makeParents(path.Dir(name)); err != nil {
		return storage.Written{}, translate(err)
	}
	return d.writeAtomic(name, write)
}

func (d *Driver) writeAtomic(name string, write func(io.Writer) (storage.Written, error)) (written storage.Written, err error) {
	temp := path.Join(tempDir, rand.Text())
	f, err := d.root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return written, translate(err)
	}
	defer func() {
		if err != nil {
			f.Close()
			_ = d.root.Remove(temp)
		}
	}()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return written, fmt.Errorf("lock temporary file: %w", err)
	}
	if written, err = write(f); err != nil {
		return written, translate(err)
	}
	if err = f.Sync(); err != nil {
		return written, translate(err)
	}
	if err = d.root.Rename(temp, name); err != nil {
		return written, translate(err)
	}
	if err = f.Close(); err != nil {
		return written, translate(err)
	}
	return written, translate(d.syncDir(path.Dir(name)))
}

func (d *Driver) makeParents(dir string) error {
	if _, err := d.root.Stat(dir); err == nil {
		return nil
	}
	if err := d.root.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for parent := path.Dir(dir); parent != "."; parent = path.Dir(parent) {
		if err := d.syncDir(parent); err != nil {
			return err
		}
	}
	return nil
}

func (d *Driver) syncDir(dir string) error {
	f, err := d.root.Open(dir)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

var partETagPattern = regexp.MustCompile(`^([0-9a-f]{64}|[A-Z2-7]{26})$`)

func checkPart(uploadID string, part storage.Part) error {
	if !uploadIDPattern.MatchString(uploadID) || part.Number < 1 || !partETagPattern.MatchString(part.ETag) {
		return storage.ErrInvalidUpload
	}
	return nil
}

func partPath(uploadID string, part storage.Part) string {
	return path.Join(multipartDir, uploadID, strconv.Itoa(part.Number)+"-"+part.ETag)
}

func translate(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return storage.ErrNotFound
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return fmt.Errorf("%w: %w", storage.ErrNoSpace, err)
	default:
		return err
	}
}
