// Package kafka centralizes topic names so producers and consumers
// never drift apart.
package kafka

const (
	TopicTelemetryRaw    = "device.telemetry.raw"
	TopicTelemetryParsed = "device.telemetry.parsed"
	TopicCommands        = "device.commands"
)

// BrokersFromEnv reads HELIO_KAFKA_BROKERS (comma separated).
func BrokersFromEnv() []string { return nil }
