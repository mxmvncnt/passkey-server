package logger

import (
	"context"
	"passkey-server/config"
    "runtime"
    "time"

	"go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
    otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/semconv/v1.45.0"
)

var otelLoggerProvider *sdklog.LoggerProvider
var otelLogger otellog.Logger

var otelSeverityMap = map[string]otellog.Severity{
	"DEBUG": otellog.SeverityDebug,
	"INFO":  otellog.SeverityInfo,
	"WARN":  otellog.SeverityWarn,
	"ERROR": otellog.SeverityError,
	"FATAL": otellog.SeverityFatal,
}

func init() {
	if config.OtlpLogEndpoint == "" {
		return
	}

	ctx := context.Background()

	exporter, err := otlploghttp.New(ctx, otlploghttp.WithEndpointURL(config.OtlpLogEndpoint))
	if err != nil {
		Errorf("Failed to create OTLP log exporter: %v", err)
		return
	}

	res, err := resource.New(ctx, 
		resource.WithAttributes(
			semconv.ServiceName("passkey-server"),
		),
	)
	if err != nil {
		Errorf("Failed to create OTLP resource: %v", err)
		return
	}

	processor := sdklog.NewBatchProcessor(exporter)
	otelLoggerProvider = sdklog.NewLoggerProvider(
		sdklog.WithProcessor(processor),
		sdklog.WithResource(res),
	)

	Info("OpenTelemetry logger initialized")
	otelLogger = otelLoggerProvider.Logger("global")
}

func ShutdownOtelLogger() {
	if otelLoggerProvider == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := otelLoggerProvider.Shutdown(ctx); err != nil {
		Errorf("Failed to shutdown OpenTelemetry logger: %v", err)
	}
}

func emitOtelLog(severityText string, message string) {
	if otelLogger == nil {
		return
	}

    var record otellog.Record

    record.SetTimestamp(time.Now())
	record.SetSeverity(otelSeverityMap[severityText])
	record.SetSeverityText(severityText)
	record.SetBody(attribute.StringValue(message))

    _, file, line, ok := runtime.Caller(2)
    if ok {
        record.AddAttributes(
			semconv.CodeFilePath(file),
			semconv.CodeLineNumber(line),
		)
    }

    otelLogger.Emit(context.Background(), record)
}
