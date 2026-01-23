// Package registry 远程服务客户端 Wire Provider Set
package registry

import "github.com/google/wire"

// ProviderSet is registry providers (remote service clients).
var ProviderSet = wire.NewSet(NewAgentClient)
