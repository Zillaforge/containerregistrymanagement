package common

type GetProjectByExtraInput struct {
	Key   string
	Value string
	_     struct{}
}
type GetProjectByExtraOutput struct {
	ID          string
	DisplayName string
	Namespace   string
	_           struct{}
}
