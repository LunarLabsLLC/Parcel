package instrumented

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

type Driver struct {
	next     storage.Driver
	name     string
	tracer   trace.Tracer
	duration *prometheus.HistogramVec
}

var _ storage.Driver = (*Driver)(nil)

func Wrap(next storage.Driver, name string, reg prometheus.Registerer) *Driver {
	d := &Driver{
		next:   next,
		name:   name,
		tracer: otel.Tracer("github.com/LunarLabsLLC/Parcel/storage"),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "parcel_storage_operation_duration_seconds",
			Help:    "Duration of storage driver operations.",
			Buckets: []float64{.001, .005, .01, .05, .1, .5, 1, 5, 30, 120},
		}, []string{"driver", "operation", "outcome"}),
	}
	reg.MustRegister(d.duration)
	return d
}

func (d *Driver) observe(ctx context.Context, operation string, fn func(context.Context) error) error {
	ctx, span := d.tracer.Start(ctx, "storage."+operation, trace.WithAttributes(attribute.String("parcel.storage.driver", d.name)))
	defer span.End()
	start := time.Now()
	err := fn(ctx)
	outcome := "ok"
	switch {
	case errors.Is(err, storage.ErrNotFound):
		outcome = "not_found"
	case errors.Is(err, storage.ErrInUse):
		outcome = "in_use"
	case errors.Is(err, storage.ErrPartStays):
		outcome = "part_stays"
	case errors.Is(err, context.Canceled):
		outcome = "canceled"
	case err != nil:
		outcome = "error"
		span.RecordError(err)
		span.SetStatus(codes.Error, operation+" failed")
	}
	d.duration.WithLabelValues(d.name, operation, outcome).Observe(time.Since(start).Seconds())
	return err
}

func (d *Driver) Put(ctx context.Context, key string, r io.Reader) (written storage.Written, err error) {
	err = d.observe(ctx, "put", func(ctx context.Context) error {
		written, err = d.next.Put(ctx, key, r)
		return err
	})
	return written, err
}

func (d *Driver) Open(ctx context.Context, key string, offset, length int64) (body io.ReadCloser, err error) {
	err = d.observe(ctx, "open", func(ctx context.Context) error {
		body, err = d.next.Open(ctx, key, offset, length)
		return err
	})
	return body, err
}

func (d *Driver) Size(ctx context.Context, key string) (size int64, err error) {
	err = d.observe(ctx, "size", func(ctx context.Context) error {
		size, err = d.next.Size(ctx, key)
		return err
	})
	return size, err
}

func (d *Driver) Delete(ctx context.Context, key string, cutReaders bool) error {
	return d.observe(ctx, "delete", func(ctx context.Context) error { return d.next.Delete(ctx, key, cutReaders) })
}

func (d *Driver) CreateMultipart(ctx context.Context, key string) (id string, err error) {
	err = d.observe(ctx, "create_multipart", func(ctx context.Context) error {
		id, err = d.next.CreateMultipart(ctx, key)
		return err
	})
	return id, err
}

func (d *Driver) PutPart(ctx context.Context, key, uploadID string, number int, r io.Reader) (part storage.Part, written storage.Written, err error) {
	err = d.observe(ctx, "put_part", func(ctx context.Context) error {
		part, written, err = d.next.PutPart(ctx, key, uploadID, number, r)
		return err
	})
	return part, written, err
}

func (d *Driver) DeletePart(ctx context.Context, key, uploadID string, part storage.Part) error {
	return d.observe(ctx, "delete_part", func(ctx context.Context) error { return d.next.DeletePart(ctx, key, uploadID, part) })
}

func (d *Driver) CompleteMultipart(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	return d.observe(ctx, "complete_multipart", func(ctx context.Context) error {
		return d.next.CompleteMultipart(ctx, key, uploadID, parts)
	})
}

func (d *Driver) AbortMultipart(ctx context.Context, key, uploadID string) error {
	return d.observe(ctx, "abort_multipart", func(ctx context.Context) error {
		return d.next.AbortMultipart(ctx, key, uploadID)
	})
}

func (d *Driver) DeleteTemporary(ctx context.Context) error {
	return d.observe(ctx, "delete_temporary", d.next.DeleteTemporary)
}

func (d *Driver) Check(ctx context.Context) error {
	return d.observe(ctx, "check", d.next.Check)
}
