package common

import "context"

type Provider interface {
	VerifyToken(context.Context, *VerifyTokenInput) (*VerifyTokenOutput, error)
	VerifySystemAdminToken(ctx context.Context, input *VerifySystemAdminTokenInput) (output *VerifySystemAdminTokenOutput, err error)

	/*
		GetMembership get membership information from iam server

		errors:
		- 17000000(internal server error)
		- 17000005(not found membership)
	*/
	GetMembership(ctx context.Context, input *GetMembershipInput) (output *GetMembershipOutput, err error)
	/*
		ListProjects returns all of projects and total count from iam server

		errors:
		- 17000000(internal server error)
	*/
	ListProjects(ctx context.Context, input *ListProjectsInput) (output *ListProjectsOutput, err error)
	/*
		GetProjecct return project info from iam server

		errors:
		- 17000000(internal server error)
	*/
	GetProject(ctx context.Context, input *GetProjectInput) (output *GetProjectOutput, err error)
	/*
		GetProjectByExtra 回傳同時滿足 Key 與 Value 的使用者，
		透過 ListProjectsByExtraValue gRPC function 以 Key,Value 作為篩選條件，
		取得所有滿足條件的使用者，以第一個專案為準，
		回傳使用者 ID 與 Namespace

		errors:
		- 17000000(internal server error)
		- 17000005(project not found)
	*/

	GetProjectByExtra(ctx context.Context, input *GetProjectByExtraInput) (output *GetProjectByExtraOutput, err error)
	GetUserByAccount(ctx context.Context, input *GetUserByAccountInput) (output *GetUserByAccountOutput, err error)
	GetUserByExtra(ctx context.Context, input *GetUserByExtraInput) (output *GetUserByExtraOutput, err error)
	GetCredential(ctx context.Context, input *GetCredentialInput) (output *GetCredentialOutput, err error)
}
