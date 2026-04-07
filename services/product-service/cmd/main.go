package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iqmalr/iqmalr-pedia/product-service/config"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/client"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/handler"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/media"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/repository"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/server"
	"github.com/iqmalr/iqmalr-pedia/product-service/internal/service"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/database"
	"github.com/iqmalr/iqmalr-pedia/product-service/pkg/migrate"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	if err := migrate.Up(cfg.Database.DSN(), "file://migrations"); err != nil {
		log.Fatalf("migrate up: %v", err)
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer func() { _ = database.Close(db) }()

	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	categorySvc := service.NewCategoryService(categoryRepo, productRepo)

	var cld *media.Cloudinary
	if cfg.Cloudinary.Enabled() {
		var cldErr error
		if strings.TrimSpace(cfg.Cloudinary.URL) != "" {
			cld, cldErr = media.NewCloudinaryFromURL(cfg.Cloudinary.URL)
		} else {
			cld, cldErr = media.NewCloudinaryFromKeys(cfg.Cloudinary.CloudName, cfg.Cloudinary.APIKey, cfg.Cloudinary.APISecret)
		}
		if cldErr != nil {
			log.Fatalf("cloudinary: %v", cldErr)
		}
		log.Println("product media: Cloudinary enabled")
	}

	var storageRoot string
	if cld == nil {
		storageRoot = cfg.Storage.Root
		if !filepath.IsAbs(storageRoot) {
			wd, err := os.Getwd()
			if err != nil {
				log.Fatalf("getwd: %v", err)
			}
			storageRoot = filepath.Clean(filepath.Join(wd, storageRoot))
		}
		if err := os.MkdirAll(storageRoot, 0755); err != nil {
			log.Fatalf("storage dir: %v", err)
		}
		log.Println("product media: local storage at", storageRoot)
	}

	vendorClient := client.NewVendorServiceClient(cfg.Internal.VendorServiceURL, cfg.Internal.APIToken)
	productSvc := service.NewProductService(productRepo, categoryRepo, cld, storageRoot, cfg.Storage.PublicBaseURL, vendorClient)
	categoryHandler := handler.NewCategoryHandler(categorySvc)
	productHandler := handler.NewProductHandler(productSvc)
	productInternalHandler := handler.NewProductInternalHandler(productRepo)

	router := gin.New()
	router.Use(gin.Recovery())
	handler.RegisterRoutes(router, categoryHandler, productHandler, storageRoot, productInternalHandler, cfg.Internal.APIToken)

	srv := server.New(router, ":"+cfg.Server.Port)

	go func() {
		log.Printf("product-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
	log.Println("server stopped")
}
