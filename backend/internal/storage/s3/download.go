package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	rangeSize = 8 << 20
	rangeTime = time.Minute
)

var ErrChanged = errors.New("stored object changed while it was read")

type download struct {
	driver  *Driver
	ctx     context.Context
	key     *string
	etag    *string
	offset  int64
	end     int64
	request context.Context
	finish  context.CancelFunc
	body    io.ReadCloser
}

func (o *download) next() error {
	length := min(rangeSize, o.end-o.offset)
	request, cancel := context.WithCancel(o.ctx)
	out, err := o.driver.client.GetObject(request, &s3.GetObjectInput{
		Bucket:  &o.driver.cfg.Bucket,
		Key:     o.key,
		IfMatch: o.etag,
		Range:   aws.String(fmt.Sprintf("bytes=%d-%d", o.offset, o.offset+length-1)),
	})
	if err != nil {
		cancel()
		err = translate(err)
		if o.etag != nil && errors.Is(err, storage.ErrNotFound) {
			return storage.ErrGone
		}
		return err
	}
	if o.etag == nil {
		o.etag = out.ETag
	}
	if aws.ToString(out.ETag) != aws.ToString(o.etag) || aws.ToInt64(out.ContentLength) != length {
		cancel()
		return errors.Join(ErrChanged, out.Body.Close())
	}
	timer := time.AfterFunc(o.driver.RangeTime, cancel)
	o.request, o.body, o.finish = request, out.Body, func() {
		timer.Stop()
		cancel()
	}
	return nil
}

func (o *download) Read(p []byte) (int, error) {
	for o.offset < o.end {
		if o.body == nil {
			if err := o.next(); err != nil {
				return 0, err
			}
		}
		n, err := o.body.Read(p)
		o.offset += int64(n)
		if err == nil {
			return n, nil
		}
		tookTooLong := o.request.Err() != nil && o.ctx.Err() == nil
		_ = o.Close()
		if err != io.EOF && !tookTooLong {
			return n, err
		}
		if n > 0 {
			return n, nil
		}
	}
	return 0, io.EOF
}

func (o *download) Close() error {
	if o.body == nil {
		return nil
	}
	o.finish()
	err := o.body.Close()
	o.body = nil
	return err
}
