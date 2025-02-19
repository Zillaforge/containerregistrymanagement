package constants

const (
	Name           = "ContainerRegistryManagement"
	PascalCaseName = "ContainerRegistryManagement"
	SnakeCaseName  = "container_registry_management"
	KebabCaseName  = "container-registry-management"
	UpperAbbrName  = "CRM"
	LowerAbbrName  = "crm"

	Kind                 = PascalCaseName
	Version              = "0.1.2"
	APIPrefix            = "/" + LowerAbbrName + "/api/"
	APIVersion           = "v1"
	GlobalConfigPath     = "etc/ASUS"
	GlobalConfigFilename = KebabCaseName + ".yaml"
	ProductUUIDFilePath  = "/sys/class/dmi/id/product_uuid"

	RequestID      = "Request-ID"
	Authentication = "Authentication"
	Controller     = "Controller"
	ControllerWork = "Controller work"
	Middleware     = "Middleware"
	GRPC           = "GRPC"
	GRPCWork       = "GRPC Work"
	Server         = "Server"
	Task           = "Task"

	HdrHostID           = "Host-ID"
	HdrLocationID       = "Location-ID"
	HdrVersionID        = "Version-ID"
	HdrAuthorization    = "Authorization"
	CtxUserID           = "ctxUserID"
	CtxUserAccount      = "ctxUserAccount"
	CtxUserDisplayName  = "CtxUserDisplayName"
	CtxIsPublicRegistry = "CtxIsPublicRegistry"
	CtxRegistry         = "CtxRegistry"

	UserIDFromKong      = "User-ID"
	UserAccountFromKong = "User-Account"
	UserNameFromKong    = "User-Name"
	SystemAdminFromKong = "System-Admin"
	SAATUserIDFromKong  = "SAAT-User-ID"

	// Header Keys
	HdrProjectIDFromKong     = "Project-ID"
	HdrUserRoleFromKong      = "User-Role"
	HdrProjectActiveFromKong = "Project-Active"

	// Context
	CtxProjectID  = "ctxProjectID"
	CtxTenantRole = "ctxTenantRole"
	CtxSAATUserID = "ctxSAATUserID"

	// Params
	ParamProjectID      = "project-id"
	ParamRepositoryName = "repository-name"
	ParamTagName        = "tag-name"
)
