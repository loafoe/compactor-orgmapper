package main

import (
	"flag"
	"os"

	tenantv1alpha1 "github.com/loafoe/provider-orgmapper/apis/tenant/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/loafoe/compactor-orgmapper/config"
	"github.com/loafoe/compactor-orgmapper/internal/watcher"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(tenantv1alpha1.SchemeBuilder.AddToScheme(scheme))
}

func main() {
	var configFile string
	flag.StringVar(&configFile, "config", "config.yaml", "Path to configuration file")
	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	cfg, err := config.Load(configFile)
	if err != nil {
		setupLog.Error(err, "unable to load config")
		os.Exit(1)
	}

	setupLog.Info("loaded configuration",
		"mode", cfg.CompactorOrgmapper.Mode,
		"outputFile", cfg.CompactorOrgmapper.RuntimeConfigFile,
		"namespace", cfg.CompactorOrgmapper.Namespace,
		"metricsBindAddress", cfg.CompactorOrgmapper.MetricsBindAddress,
	)

	// Build manager options
	mgrOpts := ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: cfg.CompactorOrgmapper.MetricsBindAddress,
		},
	}

	// Configure namespace filtering if specified
	if cfg.CompactorOrgmapper.Namespace != "" {
		mgrOpts.Cache = cache.Options{
			DefaultNamespaces: map[string]cache.Config{
				cfg.CompactorOrgmapper.Namespace: {},
			},
		}
	}

	// Get kubeconfig
	restConfig := ctrl.GetConfigOrDie()
	if cfg.CompactorOrgmapper.Kubeconfig != "" {
		var err error
		restConfig, err = ctrl.GetConfig()
		if err != nil {
			setupLog.Error(err, "unable to get kubeconfig")
			os.Exit(1)
		}
	}

	mgr, err := ctrl.NewManager(restConfig, mgrOpts)
	if err != nil {
		setupLog.Error(err, "unable to create manager")
		os.Exit(1)
	}

	// Create and add the tenant watcher
	w := watcher.New(
		mgr.GetClient(),
		mgr.GetCache(),
		cfg.CompactorOrgmapper.Mode,
		cfg.CompactorOrgmapper.RuntimeConfigFile,
		ctrl.Log,
	)

	if err := mgr.Add(w); err != nil {
		setupLog.Error(err, "unable to add watcher to manager")
		os.Exit(1)
	}

	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
