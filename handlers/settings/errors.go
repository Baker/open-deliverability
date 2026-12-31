package settings

import "errors"

var errScopeOutOfTeam = errors.New("listing alert scope references another team's monitor or group")
