package transport

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/publicpage"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

var singleRange = regexp.MustCompile(`^bytes=\d+-(\d+)$`)

func OpenObject(w http.ResponseWriter, r *http.Request, files *objects.Service, object objects.Object, audience policy.Audience) (*storage.SeekableObject, error) {
	if strings.Contains(r.Header.Get("Range"), ",") {
		r.Header.Del("Range")
	}
	var readEnd int64
	if match := singleRange.FindStringSubmatch(r.Header.Get("Range")); match != nil {
		if last, err := strconv.ParseInt(match[1], 10, 64); err == nil {
			readEnd = last + 1
		}
	}
	body, err := files.Content(r.Context(), object, audience, readEnd)
	if errors.Is(err, policy.AwaitingScan()) {
		w.Header().Set("Retry-After", strconv.Itoa(int(object.ScanWait().Seconds())))
	}
	return body, err
}

func SendObject(w http.ResponseWriter, r *http.Request, object objects.Object, body *storage.SeekableObject, log *slog.Logger) {
	defer body.Close()
	w.Header().Set("Content-Type", object.ContentType)
	w.Header().Set("ETag", object.ETag)
	http.ServeContent(IdleWriter{ResponseWriter: w}, r, "", object.UpdatedAt, body)
	switch err := body.Failure(); {
	case err == nil || r.Context().Err() != nil:
	case errors.Is(err, storage.ErrGone):
		log.InfoContext(r.Context(), "download of a deleted file ended", "object_id", object.ID)
	default:
		log.ErrorContext(r.Context(), "download stopped early", "object_id", object.ID, "error", err)
	}
}

func ContentDisposition(disposition, key string) string {
	name := publicpage.Visible(path.Base(key))
	if formatted := mime.FormatMediaType(disposition, map[string]string{"filename": name}); formatted != "" {
		return formatted
	}
	return disposition
}
