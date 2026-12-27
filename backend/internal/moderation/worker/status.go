package worker

import (
	"context"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/enrollment"
)

type Status struct {
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
	URL    *string `json:"url"`
}

func (w *Worker) Status(ctx context.Context) []Status {
	statuses := []Status{
		{Name: "clamav", Status: "not_configured", Detail: "Set PARCEL_CLAMAV_ADDR to scan files with ClamAV."},
		{Name: "hash_list", Status: "not_configured", Detail: "Set PARCEL_HASH_LIST_FILE to match files against a SHA-256 list."},
	}
	for i := range statuses {
		for _, scanner := range w.scanners {
			if scanner.Name() != statuses[i].Name {
				continue
			}
			detail, err := scanner.Check(ctx)
			statuses[i].Status, statuses[i].Detail = "ready", detail
			if err != nil {
				statuses[i].Status, statuses[i].Detail = "unavailable", err.Error()
			}
		}
	}
	for _, provider := range enrollment.Providers {
		statuses = append(statuses, Status{Name: provider.Name(), Status: "enrollment_required", Detail: provider.Reason, URL: &provider.URL})
	}
	return statuses
}
