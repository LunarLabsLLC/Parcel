package telemetry

import "go.opentelemetry.io/otel/attribute"

func serviceAttributes(service, version string) []attribute.KeyValue {
	return []attribute.KeyValue{attribute.String("service.name", service), attribute.String("service.version", version)}
}
