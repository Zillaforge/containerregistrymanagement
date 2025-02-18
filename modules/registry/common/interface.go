package common

import "context"

type Provider interface {
	ListRepositories(context.Context, *ListRepositoriesInput) (*ListRepositoriesOutput, error)
	GetRepository(context.Context, *GetRepositoryInput) (*GetRepositoryOutput, error)
	UpdateRepository(context.Context, *UpdateRepositoryInput) (*UpdateRepositoryOutput, error)
	DeleteRepository(context.Context, *DeleteRepositoryInput) (*DeleteRepositoryOutput, error)

	// Registry
	CreateRegistry(context.Context, *CreateRegistryInput) (*CreateRegistryOutput, error)
	DeleteRegistry(context.Context, *DeleteRegistryInput) (*DeleteRegistryOutput, error)
	GetRegistry(context.Context, *GetRegistryInput) (*GetRegistryOutput, error)
	ListRegistries(context.Context, *ListRegistriesInput) (*ListRegistriesOutput, error)
	UpdateRegistry(context.Context, *UpdateRegistryInput) (*UpdateRegistryOutput, error)

	// Member
	CreateMember(context.Context, *CreateMemberInput) (*CreateMemberOutput, error)

	// Group
	CreateGroup(context.Context, *CreateGroupInput) (*CreateGroupOutput, error)
	DeleteGroup(context.Context, *DeleteGroupInput) (*DeleteGroupOutput, error)
	SearchGroup(context.Context, *SearchGroupInput) (*SearchGroupOutput, error)
	ListGroups(context.Context, *ListGroupsInput) (*ListGroupsOutput, error)

	// Artifact
	ListArtifacts(context.Context, *ListArtifactsInput) (*ListArtifactsOutput, error)
	DeleteArtifact(context.Context, *DeleteArtifactInput) (*DeleteArtifactOutput, error)
	DeleteTag(context.Context, *DeleteTagInput) (*DeleteTagOutput, error)
}
