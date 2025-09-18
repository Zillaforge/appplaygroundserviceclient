package aps

import (
	"context"

	"github.com/Zillaforge/appplaygroundserviceclient/pb"
)

var (
	apsClient ClientFuncs
)

func ReplaceGlobals(funcs ClientFuncs) {
	apsClient = funcs
}

type ClientFuncs interface {
	// Project
	ListProjects(*pb.ListInput, ...context.Context) (*pb.ListProjectsOutput, error)
	CreateProject(*pb.ProjectInfo, ...context.Context) (*pb.ProjectInfo, error)
	GetProject(*pb.GetInput, ...context.Context) (*pb.ProjectInfo, error)
	DeleteProject(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)
	SyncProjects(...context.Context) error

	// Module Category
	ListModuleCategories(*pb.ListInput, ...context.Context) (*pb.ListModuleCategoriesOutput, error)
	CreateModuleCategory(*pb.ModuleCategoryInfo, ...context.Context) (*pb.ModuleCategoryInfo, error)
	GetModuleCategory(*pb.GetInput, ...context.Context) (*pb.ModuleCategoryInfo, error)
	UpdateModuleCategory(*pb.UpdateModuleCategoryInput, ...context.Context) (*pb.ModuleCategoryInfo, error)
	DeleteModuleCategory(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)

	// Module
	ListModules(*pb.ListWithLanguageInput, ...context.Context) (*pb.ListModulesOutput, error)
	CreateModule(*pb.ModuleInfo, ...context.Context) (*pb.ModuleDetail, error)
	GetModule(*pb.GetWithLanguageInput, ...context.Context) (*pb.ModuleDetail, error)
	UpdateModule(*pb.UpdateModuleInput, ...context.Context) (*pb.ModuleDetail, error)
	DeleteModule(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)

	// Module Acl
	ListModuleAcls(*pb.ListInput, ...context.Context) (*pb.ListModuleAclsOutput, error)
	CreateModuleAclBatch(*pb.ModuleAclBatchInfo, ...context.Context) (*pb.ModuleAclBatchInfo, error)
	GetModuleAcl(*pb.GetInput, ...context.Context) (*pb.ModuleAclInfo, error)
	DeleteModuleAcl(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)

	// Module Join Module Acl
	ListModuleJoinModuleAcls(*pb.ListModuleJoinModuleAclsInput, ...context.Context) (*pb.ListModuleJoinModuleAclsOutput, error)

	// Application
	ListApplications(*pb.ListWithLanguageInput, ...context.Context) (*pb.ListApplicationsOutput, error)
	CreateApplication(*pb.CreateApplicationInput, ...context.Context) (*pb.ApplicationDetail, error)
	GetApplication(*pb.GetWithLanguageInput, ...context.Context) (*pb.ApplicationDetail, error)
	UpdateApplication(*pb.UpdateApplicationInput, ...context.Context) (*pb.ApplicationDetail, error)
	DeleteApplication(*pb.DeleteApplicationInput, ...context.Context) (*pb.DeleteOutput, error)
	GetAppLogs(*pb.GetAppLogsInput, ...context.Context) (*pb.GetAppLogsOutput, error)

	// Instance
	ListInstances(*pb.ListInput, ...context.Context) (*pb.ListInstancesOutput, error)
	CreateInstance(*pb.InstanceInfo, ...context.Context) (*pb.InstanceDetail, error)
	GetInstance(*pb.GetInput, ...context.Context) (*pb.InstanceDetail, error)
	UpdateInstance(*pb.UpdateInstanceInput, ...context.Context) (*pb.InstanceDetail, error)
	DeleteInstance(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)
	AssociateFloatingIP(*pb.UpdateFIPInput, ...context.Context) (*pb.InstanceDetail, error)
	DisassociateFloatingIP(*pb.UpdateFIPInput, ...context.Context) (*pb.InstanceDetail, error)

	// Metering
	ListMeterings(*pb.ListInput, ...context.Context) (*pb.ListMeteringsOutput, error)
	UpdateMetering(*pb.UpdateMeteringInput, ...context.Context) (*pb.MeteringInfo, error)
	GetMetering(*pb.GetInput, ...context.Context) (*pb.MeteringInfo, error)
	DeleteMetering(*pb.DeleteMeteringInput, ...context.Context) (*pb.DeleteMeteringOutput, error)
	CreateMetering(*pb.MeteringInfo, ...context.Context) (*pb.MeteringInfo, error)

	// App Credential
	ListAppCredentials(*pb.ListInput, ...context.Context) (*pb.ListAppCredentialsOutput, error)
	CreateAppCredential(*pb.AppCredentialInfo, ...context.Context) (*pb.AppCredentialInfo, error)
	GetAppCredential(*pb.GetAppCredentialInput, ...context.Context) (*pb.AppCredentialInfo, error)
	DeleteAppCredential(*pb.DeleteInput, ...context.Context) (*pb.DeleteOutput, error)
}
