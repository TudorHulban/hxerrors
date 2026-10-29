package hxerrors

const (
	OSExitForConfigurationIssues        = 10 // Invalid environment variables, missing config files, or parse errors at startup.
	OSExitForDatabaseIssues             = 11 // Relational/document database connection or primary query failures (Postgres, MySQL, Mongo).
	OSExitForRepositoryIssues           = 12 // Data access layer failures not directly caused by DB driver/connection drops.
	OSExitForRepositoryMigrationsIssues = 13 // Database migration script failures or schema version mismatches.
	OSExitForServiceIssues              = 14 // Business logic or domain service initialization/runtime failures.
	OSExitForApplicationIssues          = 15 // General application-level orchestration or lifecycle errors.
	OSExitForFileOperationsIssues       = 16 // Local disk read/write, permission denials, or missing file errors.
	OSExitForTCPIssues                  = 17 // Low-level TCP socket binding, listener, or dial failures.
	OSExitForGRPCIssues                 = 18 // gRPC server/client communication setup or serialization failures.
	OSExitForConnectivityIssues         = 19 // External network reachability or DNS resolution failures.
	OSExitForFixtureIssues              = 20 // Test fixture loading or seeding failures (if running in seed/test mode).
	OSExitForWebServerIssues            = 21 // HTTP router, middleware, or server startup/binding failures.
	OSExitForControllerIssues           = 22 // Transport handler layer configuration failures.
	OSExitForLoggingIssues              = 23 // Logger initialization or core output sink failures (e.g., cannot open log file).
	OSExitForInfrastructureIssues       = 24 // General cloud/infra resource allocation or environment connection failures.
	OSExitForStorageIssues              = 25 // Object or blob storage operations (e.g., AWS S3, GCS, bucket permission errors).
	OSExitForPersistenceIssues          = 26 // Lightweight state layers, key-value stores (e.g., Redis, BadgerDB), or session caches.
	OSExitForMessagingIssues            = 27
	OSExitForCryptoIssues               = 28
)
