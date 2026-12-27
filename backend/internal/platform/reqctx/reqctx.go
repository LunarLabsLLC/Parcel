package reqctx

import (
	"context"
	"net/netip"
)

type Info struct {
	RequestID string
	ClientIP  netip.Addr
	UserAgent string
}

type key struct{}

func With(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, key{}, info)
}

func From(ctx context.Context) Info {
	info, _ := ctx.Value(key{}).(Info)
	return info
}

func (i Info) IP() *netip.Addr {
	if !i.ClientIP.IsValid() {
		return nil
	}
	ip := i.ClientIP
	return &ip
}
