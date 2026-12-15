package service

// Service is the annotation-agent service aggregation entry.
var Service = new(serviceGroup)

type serviceGroup struct {
	Permission        PermissionService
	Access            AccessService
	Profile           ProfileService
	PromptVersion     PromptVersionService
	SessionBinding    SessionBindingService
	Workspace         WorkspaceService
	DeletionRequest   DeletionRequestService
	MessageAnnotation MessageAnnotationService
	Export            ExportService
}
