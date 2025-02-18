package common

type CreateGroupInput struct {
	Name      string
	ProjectDN string
}

type CreateGroupOutput struct {
	GroupInfo
}
