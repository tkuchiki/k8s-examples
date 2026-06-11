package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func initTracer() *sdktrace.TracerProvider {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "otel-collector:4317"
	}

	exporter, err := otlptracegrpc.New(context.Background(),
		otlptracegrpc.WithInsecure(),
		otlptracegrpc.WithEndpoint(endpoint),
	)
	if err != nil {
		log.Fatalf("failed to create OTLP trace exporter: %v", err)
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName("cpu-throttling-demo"),
		),
	)
	if err != nil {
		log.Fatalf("failed to create resource: %v", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	return tp
}

func cpuIntensiveTask(iterations int) {
	// A dummy CPU intensive task: hashing strings
	for i := 0; i < iterations; i++ {
		hash := sha256.New()
		hash.Write([]byte(fmt.Sprintf("compute-heavy-task-%d", i)))
		_ = hash.Sum(nil)
	}
}

func workHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tracer := otel.Tracer("demo-tracer")
	ctx, span := tracer.Start(ctx, "workHandler")
	defer span.End()

	itersStr := r.URL.Query().Get("iters")
	iters := 100000 // Default value
	if i, err := strconv.Atoi(itersStr); err == nil && i > 0 {
		iters = i
	}

	span.SetAttributes(attribute.Int("work.iterations", iters))

	start := time.Now()
	log.Printf("[INFO] Starting CPU intensive work (iters: %d)", iters)

	// Simulate work in multiple segments to see longer spans in Jaeger
	segments := 5
	segmentIters := iters / segments

	for i := 0; i < segments; i++ {
		_, segSpan := tracer.Start(ctx, fmt.Sprintf("segment-%d", i))
		cpuIntensiveTask(segmentIters)
		segSpan.End()
	}

	elapsed := time.Since(start)
	log.Printf("[INFO] Finished work. Wall-clock elapsed time: %s", elapsed)

	// Inform client
	fmt.Fprintf(w, "Work done in %s (iters: %d)\n", elapsed, iters)
}

func main() {
	tp := initTracer()
	defer func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/work", otelhttp.NewHandler(http.HandlerFunc(workHandler), "WorkEndpoint"))

	port := ":8080"
	log.Printf("Starting server on %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
