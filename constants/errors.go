package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1400xxxx: grpc
	GRPCInternalServerErrCode            = 14000000
	GRPCInternalServerErrMsg             = "internal server error"
	GRPCEndOfFileErrCode                 = 14000001
	GRPCEndOfFileErrMsg                  = "eof"
	GRPCMembershipNotFoundErrCode        = 14000002
	GRPCMembershipNotFoundErrMsg         = "membership not found"
	GRPCWhereBindingErrCode              = 14000003
	GRPCWhereBindingErrMsg               = "where binding error"
	GRPCOneOfResourcesNotFoundErrCode    = 14000004
	GRPCOneOfResourcesNotFoundErrMsg     = "one of resources not found"
	GRPCOneOrMoreExtraKeyNotFoundErrCode = 14000005
	GRPCOneOrMoreExtraKeyNotFoundErrMsg  = "one or more extra key not found"
	GRPCNotSupportTypeErrCode            = 14000006
	GRPCNotSupportTypeErrMsg             = "not support type"
	GRPCUnspecifiedErrCode               = 14000007
	GRPCUnspecifiedErrMsg                = "%s"

	// 1401xxxx: Project
	GRPCProjectExistErrCode    = 14010000
	GRPCProjectExistErrMsg     = "project exist"
	GRPCProjectNotFoundErrCode = 14010001
	GRPCProjectNotFoundErrMsg  = "project not found"

	// 1402xxxx: Module Category
	GRPCModuleCategoryExistErrCode    = 14020000
	GRPCModuleCategoryExistErrMsg     = "module category exist"
	GRPCModuleCategoryNotFoundErrCode = 14020001
	GRPCModuleCategoryNotFoundErrMsg  = "module category not found"
	GRPCModuleCategoryInUseErrCode    = 14020002
	GRPCModuleCategoryInUseErrMsg     = "module category already in use"

	// 1403xxxx: Module
	GRPCModuleExistErrCode              = 14030000
	GRPCModuleExistErrMsg               = "module exist"
	GRPCModuleNotFoundErrCode           = 14030001
	GRPCModuleNotFoundErrMsg            = "module not found"
	GRPCModuleInUseErrCode              = 14030002
	GRPCModuleInUseErrMsg               = "module already in use"
	GRPCStateNotFoundErrCode            = 14030003
	GRPCStateNotFoundErrMsg             = "state not found"
	GRPCInvalidStateTransitionErrCode   = 14030004
	GRPCInvalidStateTransitionErrMsg    = "invalid state transition"
	GRPCGetModuleQuestionsFailedErrCode = 14030005
	GRPCGetModuleQuestionsFailedErrMsg  = "get module questions failed"

	// 1404xxxx: ModuleAcl
	GRPCModuleAclExistErrCode    = 14040000
	GRPCModuleAclExistErrMsg     = "module acl exist"
	GRPCModuleAclNotFoundErrCode = 14040001
	GRPCModuleAclNotFoundErrMsg  = "module acl not found"

	// 1405xxxx: ModuleJoinModuleAcl
	GRPCModuleJoinModuleAclExistErrCode    = 14050000
	GRPCModuleJoinModuleAclExistErrMsg     = "module join module acl exist"
	GRPCModuleJoinModuleAclNotFoundErrCode = 14050001
	GRPCModuleJoinModuleAclNotFoundErrMsg  = "module join module acl not found"

	// 1406xxxx: Application
	GRPCApplicationExistErrCode        = 14060000
	GRPCApplicationExistErrMsg         = "application exist"
	GRPCApplicationNotFoundErrCode     = 14060001
	GRPCApplicationNotFoundErrMsg      = "application not found"
	GRPCApplicationInUseErrCode        = 14060002
	GRPCApplicationInUseErrMsg         = "application already in use"
	GRPCApplicationIsProcessingErrCode = 14060003
	GRPCApplicationIsProcesingErrMsg   = "application is processing"
	GRPCQuizModuleErrCode              = 14060004
	GRPCQuizModuleErrMsg               = "quiz module error: [%s]"

	// 1407xxxx: Instance
	GRPCInstanceExistErrCode         = 14070000
	GRPCInstanceExistErrMsg          = "instance exist"
	GRPCInstanceNotFoundErrCode      = 14070001
	GRPCInstanceNotFoundErrMsg       = "instance not found"
	GRPCPortIDNotFoundErrCode        = 14070002
	GRPCPortIDNotFoundErrMsg         = "port id not found"
	GRPCFloatingIPNotFoundErrCode    = 14070003
	GRPCFloatingIPNotFoundErrMsg     = "floating ip not found"
	GRPCInstanceAlreadyHasFIPErrCode = 14070004
	GRPCInstanceAlreadyHasFIErrMsg   = "instance already has floating ip"
	GRPCFIPCannotBeUseErrCode        = 14070005
	GRPCFIPCannotBeUseErrMsg         = "floating ip can not be use"
	GRPCInstanceHasNoFIPErrCode      = 14070006
	GRPCInstanceHasNoFIErrMsg        = "instance has no floating ip"

	// 1408xxxx: Metering
	GRPCMeteringNotFoundErrCode = 14080000
	GRPCMeteringNotFoundErrMsg  = "metering not found"

	// 1409xxxx: AppCredential
	GRPCAppCredentialExistErrCode    = 14090000
	GRPCAppCredentialExistErrMsg     = "app credential exist"
	GRPCAppCredentialNotFoundErrCode = 14090001
	GRPCAppCredentialNotFoundErrMsg  = "app credential not found"
)

var (
	// 14000000(internal server error)
	GRPCInternalServerErr = tkErr.Error(GRPCInternalServerErrCode, GRPCInternalServerErrMsg)
	// 14000001(eof)
	GRPCEndOfFileErr = tkErr.Error(GRPCEndOfFileErrCode, GRPCEndOfFileErrMsg)
	// 14000002(membership not found)
	GRPCMembershipNotFoundErr = tkErr.Error(GRPCMembershipNotFoundErrCode, GRPCMembershipNotFoundErrMsg)
	// 14000003(where binding error)
	GRPCWhereBindingErr = tkErr.Error(GRPCWhereBindingErrCode, GRPCWhereBindingErrMsg)
	// 14000004(one of resources not found)
	GRPCOneOfResourcesNotFoundErr = tkErr.Error(GRPCOneOfResourcesNotFoundErrCode, GRPCOneOfResourcesNotFoundErrMsg)
	// 14000005(one or more extra key not found)
	GRPCOneOrMoreExtraKeyNotFoundErr = tkErr.Error(GRPCOneOrMoreExtraKeyNotFoundErrCode, GRPCOneOrMoreExtraKeyNotFoundErrMsg)
	// 14000006(not support type)
	GRPCNotSupportTypeErr = tkErr.Error(GRPCNotSupportTypeErrCode, GRPCNotSupportTypeErrMsg)
	// 14000007(%s)
	GRPCUnspecifiedErr = tkErr.Error(GRPCUnspecifiedErrCode, GRPCUnspecifiedErrMsg)

	// 14010000(project exist)
	GRPCProjectExistErr = tkErr.Error(GRPCProjectExistErrCode, GRPCProjectExistErrMsg)
	// 14010001(project not found)
	GRPCProjectNotFoundErr = tkErr.Error(GRPCProjectNotFoundErrCode, GRPCProjectNotFoundErrMsg)

	// 14020000(module category exist)
	GRPCModuleCategoryExistErr = tkErr.Error(GRPCModuleCategoryExistErrCode, GRPCModuleCategoryExistErrMsg)
	// 14020001(module category not found)
	GRPCModuleCategoryNotFoundErr = tkErr.Error(GRPCModuleCategoryNotFoundErrCode, GRPCModuleCategoryNotFoundErrMsg)
	// 14020002(module category already in use)
	GRPCModuleCategoryInUseErr = tkErr.Error(GRPCModuleCategoryInUseErrCode, GRPCModuleCategoryInUseErrMsg)

	// 14030000(module exist)
	GRPCModuleExistErr = tkErr.Error(GRPCModuleExistErrCode, GRPCModuleExistErrMsg)
	// 14030001(module not found)
	GRPCModuleNotFoundErr = tkErr.Error(GRPCModuleNotFoundErrCode, GRPCModuleNotFoundErrMsg)
	// 14030002(module already in use)
	GRPCModuleInUseErr = tkErr.Error(GRPCModuleInUseErrCode, GRPCModuleInUseErrMsg)
	// 14030003(state not found)
	GRPCStateNotFoundErr = tkErr.Error(GRPCStateNotFoundErrCode, GRPCStateNotFoundErrMsg)
	// 14030004(invalid state transition)
	GRPCInvalidStateTransitionErr = tkErr.Error(GRPCInvalidStateTransitionErrCode, GRPCInvalidStateTransitionErrMsg)
	// 14030005(get module questions failed)
	GRPCGetModuleQuestionsFailedErr = tkErr.Error(GRPCGetModuleQuestionsFailedErrCode, GRPCGetModuleQuestionsFailedErrMsg)

	// 14040000(module acl exist)
	GRPCModuleAclExistErr = tkErr.Error(GRPCModuleAclExistErrCode, GRPCModuleAclExistErrMsg)
	// 14040001(module acl not found)
	GRPCModuleAclNotFoundErr = tkErr.Error(GRPCModuleAclNotFoundErrCode, GRPCModuleAclNotFoundErrMsg)

	// 14050000(module join module acl exist)
	GRPCModuleJoinModuleAclExistErr = tkErr.Error(GRPCModuleJoinModuleAclExistErrCode, GRPCModuleJoinModuleAclExistErrMsg)
	// 14050001(module join module acl not found)
	GRPCModuleJoinModuleAclNotFoundErr = tkErr.Error(GRPCModuleJoinModuleAclNotFoundErrCode, GRPCModuleJoinModuleAclNotFoundErrMsg)

	// 14060000(application exist)
	GRPCApplicationExistErr = tkErr.Error(GRPCApplicationExistErrCode, GRPCApplicationExistErrMsg)
	// 14060001(application not found)
	GRPCApplicationNotFoundErr = tkErr.Error(GRPCApplicationNotFoundErrCode, GRPCApplicationNotFoundErrMsg)
	// 14060002(application already in use)
	GRPCApplicationInUseErr = tkErr.Error(GRPCApplicationInUseErrCode, GRPCApplicationInUseErrMsg)
	// 14060003(application is processing)
	GRPCApplicationIsProcessingErr = tkErr.Error(GRPCApplicationIsProcessingErrCode, GRPCApplicationIsProcesingErrMsg)
	// 14060004(quiz module error) ex. quiz module error: [flavor (3fe78aca-3ac7-4051-a1f0-5baf3d20443f) not found]
	GRPCQuizModuleErr = tkErr.Error(GRPCQuizModuleErrCode, GRPCQuizModuleErrMsg)

	// 14070000(instance exist)
	GRPCInstanceExistErr = tkErr.Error(GRPCInstanceExistErrCode, GRPCInstanceExistErrMsg)
	// 14070001(instance not found)
	GRPCInstanceNotFoundErr = tkErr.Error(GRPCInstanceNotFoundErrCode, GRPCInstanceNotFoundErrMsg)
	// 14070002(port id not found)
	GRPCPortIDNotFoundErr = tkErr.Error(GRPCPortIDNotFoundErrCode, GRPCPortIDNotFoundErrMsg)
	// 14070003(floating ip not found)
	GRPCFloatingIPNotFoundErr = tkErr.Error(GRPCFloatingIPNotFoundErrCode, GRPCFloatingIPNotFoundErrMsg)
	// 14070004(instance already has floating ip)
	GRPCInstanceAlreadyHasFIPErr = tkErr.Error(GRPCInstanceAlreadyHasFIPErrCode, GRPCInstanceAlreadyHasFIErrMsg)
	// 14070005(floating ip can not be use)
	GRPCFIPCannotBeUseErr = tkErr.Error(GRPCFIPCannotBeUseErrCode, GRPCFIPCannotBeUseErrMsg)
	// 14070006(instance has no floating ip)
	GRPCInstanceHasNoFIPErr = tkErr.Error(GRPCInstanceHasNoFIPErrCode, GRPCInstanceHasNoFIErrMsg)

	// 14080000(metering not found)
	GRPCMeteringNotFoundErr = tkErr.Error(GRPCMeteringNotFoundErrCode, GRPCMeteringNotFoundErrMsg)

	// 14090000(app credential exist)
	GRPCAppCredentialExistErr = tkErr.Error(GRPCAppCredentialExistErrCode, GRPCAppCredentialExistErrMsg)
	// 14090001(app credential not found)
	GRPCAppCredentialNotFoundErr = tkErr.Error(GRPCAppCredentialNotFoundErrCode, GRPCAppCredentialNotFoundErrMsg)
)
