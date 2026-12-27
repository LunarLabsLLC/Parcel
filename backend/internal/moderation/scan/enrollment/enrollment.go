package enrollment

import (
	"context"
	"errors"
	"fmt"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
)

var ErrRequired = errors.New("requires operator enrollment")

type Provider struct {
	name   string
	URL    string
	Reason string
}

var Providers = []Provider{
	{
		name:   "photodna",
		URL:    "https://www.microsoft.com/en-us/photodna/cloudservice",
		Reason: "Microsoft approves each operator before it gives access. Parcel has no PhotoDNA client yet.",
	},
	{
		name:   "cloudflare_csam",
		URL:    "https://developers.cloudflare.com/cache/reference/csam-scanning/",
		Reason: "The operator turns this on in the Cloudflare dashboard. It checks traffic in Cloudflare's cache and cannot be called by Parcel.",
	},
}

func Find(name string) (Provider, bool) {
	for _, p := range Providers {
		if p.name == name {
			return p, true
		}
	}
	return Provider{}, false
}

var _ scan.Scanner = Provider{}

func (p Provider) Name() string { return p.name }

func (Provider) Finds() string { return scan.KnownHash }

func (p Provider) Check(context.Context) (string, error) {
	return "", fmt.Errorf("%s %w: %s See %s", p.name, ErrRequired, p.Reason, p.URL)
}

func (p Provider) Scan(ctx context.Context, _ *scan.Subject) (*scan.Match, error) {
	_, err := p.Check(ctx)
	return nil, err
}
