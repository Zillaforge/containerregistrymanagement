package constants

import (
	"fmt"
	"strconv"
)

/*
ServiceID: an int [ 0 - 99 ]
Service.ID 註冊後就無法更改，要是要更改請要通知 UI/UX Team或 Nokia Du(杜岳霖)
註冊 ServiceID請至 gitlab wiki 表格
(<gitlab-url>/aes/pegasus-guide/pegasuscontainerimagebuilder/-/wikis/develop-environment-(docker-compose)#serviceid-table)

actionIDRange: 代表 ActionID 的數量上限
如果 actionIDRange 是 1000, 代表 ActionID: [ 0 - 999 ] + serviceID * 1000
Ex: serviceID = 14, actionIDRange = 1000, ActionID: [ 14000 - 14999 ]
*/
const (
	serviceID     = 22
	actionIDRange = 1000
)

var (
	accessLoggerInfoNameMap map[string]*AccessLoggerInfo = make(map[string]*AccessLoggerInfo)
	accessLoggerInfoIDMap   map[int]*AccessLoggerInfo    = make(map[int]*AccessLoggerInfo)
)

type AccessLoggerInfo struct {
	// ID 固定正數值且不可以重複
	ID int
	// Name 須具備標準格式
	Name string
}

func new(id int, name string) AccessLoggerInfo {
	if id >= actionIDRange || id < 0 {
		id = id % actionIDRange
	}
	id = id + serviceID*actionIDRange
	alInfo := AccessLoggerInfo{id, name}

	if _, exist := accessLoggerInfoNameMap[alInfo.Name]; exist {
		panic(fmt.Sprintf("access logger name is duplicate: %s", alInfo.Name))
	}
	if _, exist := accessLoggerInfoIDMap[alInfo.ID]; exist {
		panic(fmt.Sprintf("access logger id is duplicate: %d", alInfo.ID))
	}
	accessLoggerInfoNameMap[alInfo.Name] = &alInfo
	accessLoggerInfoIDMap[alInfo.ID] = &alInfo
	return alInfo
}

func GetAccessLoggerInfo(name string) *AccessLoggerInfo {
	if v, ok := accessLoggerInfoNameMap[name]; ok {
		return v
	}
	return nil
}

func GetAccessLoggerServiceIDStr() string {
	return strconv.Itoa(serviceID)
}

var (
	// Category name : system
	// CategoryName=system通常運作於系統本身或使用者/管理者的間接行為。
	// e.g. SysAsyncPublishProcess AccessLoggerInfo = new(999, "system:SysAsyncPublishProcess")
	SystemGetDetailVersions       AccessLoggerInfo = new(900, "system:GetDetailVersions")
	SystemGetSystemConfigurations AccessLoggerInfo = new(901, "system:GetSystemConfigurations")
	SystemListLogs                AccessLoggerInfo = new(902, "system:ListLogs")
	SystemDownloadLog             AccessLoggerInfo = new(903, "system:DownloadLog")
	SystemGetScopes               AccessLoggerInfo = new(904, "system:GetScopes")
	MetricsGetMetrics             AccessLoggerInfo = new(905, "system:GetMetrics")

	// cri: Container Runtime Interface
	CriLogin AccessLoggerInfo = new(100, "cri:Login")
	CriPush  AccessLoggerInfo = new(101, "cri:Push")
	CriPull  AccessLoggerInfo = new(102, "cri:Pull")

	UserVersion                AccessLoggerInfo = new(200, "user:Version")
	UserGetRegistry            AccessLoggerInfo = new(201, "user:GetRegistry")
	UserListRepositories       AccessLoggerInfo = new(202, "user:ListRepositories")
	UserGetRepository          AccessLoggerInfo = new(203, "user:GetRepository")
	UserDeleteRepository       AccessLoggerInfo = new(204, "user:DeleteRepository")
	UserListTags               AccessLoggerInfo = new(205, "user:ListTags")
	UserCreateTag              AccessLoggerInfo = new(206, "user:CreateTag")
	UserGetTag                 AccessLoggerInfo = new(207, "user:GetTag")
	UserDeleteTag              AccessLoggerInfo = new(208, "user:DeleteTag")
	UserUpdateRepository       AccessLoggerInfo = new(209, "user:UpdateRepository")
	UserListPublicRepositories AccessLoggerInfo = new(210, "user:ListPublicRepositories")
	UserListRepositoryTags     AccessLoggerInfo = new(211, "user:ListRepositoryTags")

	AdminVersions         AccessLoggerInfo = new(300, "admin:Versions")
	AdminListRegistries   AccessLoggerInfo = new(301, "admin:ListRegistries")
	AdminGetRegistry      AccessLoggerInfo = new(302, "admin:GetRegistry")
	AdminUpdateRegistry   AccessLoggerInfo = new(303, "admin:UpdateRegistry")
	AdminDeleteRegistry   AccessLoggerInfo = new(304, "admin:DeleteRegistry")
	AdminListRepositories AccessLoggerInfo = new(305, "admin:ListRepositories")
	AdminGetRepository    AccessLoggerInfo = new(306, "admin:GetRepository")
	AdminUpdateRepository AccessLoggerInfo = new(307, "admin:UpdateRepository")
	AdminDeleteRepository AccessLoggerInfo = new(308, "admin:DeleteRepository")
	AdminListTags         AccessLoggerInfo = new(309, "admin:ListTags")
	AdminCreateTag        AccessLoggerInfo = new(310, "admin:CreateTag")
	AdminGetTag           AccessLoggerInfo = new(311, "admin:GetTag")
	AdminDeleteTag        AccessLoggerInfo = new(312, "admin:DeleteTag")
)
