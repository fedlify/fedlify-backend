package main

import (
        "context"
        "log"

        "github.com/fedlify/fedlify-backend/internal/pkg/config"
        "github.com/fedlify/fedlify-backend/internal/pkg/logger"
        "github.com/fedlify/fedlify-backend/internal/pkg/server"
        ehrv1 "github.com/fedlify/fedlify-backend/gen/go/ehr/v1"
        grpcserver "github.com/fedlify/fedlify-backend/services/ehr/grpc"
        "github.com/fedlify/fedlify-backend/services/ehr/internal/adapter"
        "github.com/fedlify/fedlify-backend/services/ehr/internal/usecase"
)

func main() {
        ctx := context.Background()
        cfg, err := config.Load(ctx)
        if err != nil {
                log.Fatalf("ehr config: %v", err)
        }
        logr := logger.New(cfg)

        fhir := adapter.NewMemoryFHIRClient()
        hl7 := adapter.NewMemoryHL7Publisher()
        audit := adapter.NewMemoryAuditSink()
        svc := usecase.New(fhir, hl7, audit)
        grpcSrv := grpcserver.NewServer(svc)

        g, err := server.NewGRPCServer(50055)
        if err != nil {
                log.Fatalf("failed to init grpc server: %v", err)
        }
        ehrv1.RegisterEHRServiceServer(g.Server, grpcSrv)

        go func() {
                if err := g.Start(); err != nil {
                        logr.Error("ehr grpc stopped", "error", err)
                }
        }()

        logr.Info("ehr service ready", "port", 50055)
        select {}
}
