package watcher

import (
	"context"
	"sync"

	xpv1 "github.com/crossplane/crossplane-runtime/v2/apis/common/v1"
	"github.com/go-logr/logr"
	tenantv1alpha1 "github.com/loafoe/provider-orgmapper/apis/tenant/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	k8scache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/loafoe/compactor-orgmapper/internal/overrides"
)

// TenantWatcher watches Tenant CRs and generates override files.
type TenantWatcher struct {
	client     client.Client
	cache      cache.Cache
	mode       string
	outputFile string
	logger     logr.Logger

	mu sync.Mutex
}

// New creates a new TenantWatcher.
func New(c client.Client, cache cache.Cache, mode, outputFile string, logger logr.Logger) *TenantWatcher {
	return &TenantWatcher{
		client:     c,
		cache:      cache,
		mode:       mode,
		outputFile: outputFile,
		logger:     logger.WithName("watcher"),
	}
}

// Start implements manager.Runnable and starts the watcher.
func (w *TenantWatcher) Start(ctx context.Context) error {
	w.logger.Info("starting tenant watcher", "mode", w.mode, "outputFile", w.outputFile)

	// Get informer for Tenant CRs
	informer, err := w.cache.GetInformer(ctx, &tenantv1alpha1.Tenant{})
	if err != nil {
		return err
	}

	// Register event handlers
	_, err = informer.AddEventHandler(k8scache.ResourceEventHandlerFuncs{
		AddFunc:    w.onTenantChange,
		UpdateFunc: func(_, new interface{}) { w.onTenantChange(new) },
		DeleteFunc: w.onTenantChange,
	})
	if err != nil {
		return err
	}

	// Do an initial sync
	w.syncOverrides(ctx)

	// Block until context is cancelled
	<-ctx.Done()
	w.logger.Info("tenant watcher stopped")
	return nil
}

// onTenantChange is called when a Tenant CR is added, updated, or deleted.
func (w *TenantWatcher) onTenantChange(obj interface{}) {
	ctx := context.Background()
	w.syncOverrides(ctx)
}

// syncOverrides lists all ready and synced tenants and writes the overrides file.
func (w *TenantWatcher) syncOverrides(ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()

	tenants, err := w.listReadySyncedTenants(ctx)
	if err != nil {
		w.logger.Error(err, "failed to list tenants")
		return
	}

	content, err := overrides.RenderConfig(tenants, w.mode)
	if err != nil {
		w.logger.Error(err, "failed to render overrides config")
		return
	}

	if err := overrides.WriteFile(w.outputFile, content); err != nil {
		w.logger.Error(err, "failed to write overrides file")
		return
	}

	w.logger.Info("overrides file updated", "tenants", len(tenants))
}

// listReadySyncedTenants returns all tenants that are both Ready and Synced.
func (w *TenantWatcher) listReadySyncedTenants(ctx context.Context) ([]tenantv1alpha1.Tenant, error) {
	var tenantList tenantv1alpha1.TenantList
	if err := w.client.List(ctx, &tenantList); err != nil {
		return nil, err
	}

	var ready []tenantv1alpha1.Tenant
	for _, t := range tenantList.Items {
		if IsReadyAndSynced(t) {
			ready = append(ready, t)
		}
	}
	return ready, nil
}

// IsReadyAndSynced checks if a tenant has both Ready=True and Synced=True conditions.
func IsReadyAndSynced(t tenantv1alpha1.Tenant) bool {
	var readyTrue, syncedTrue bool

	for _, cond := range t.Status.Conditions {
		if cond.Type == xpv1.TypeReady && cond.Status == corev1.ConditionTrue {
			readyTrue = true
		}
		if cond.Type == xpv1.TypeSynced && cond.Status == corev1.ConditionTrue {
			syncedTrue = true
		}
	}

	return readyTrue && syncedTrue
}
