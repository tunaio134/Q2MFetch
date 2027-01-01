package main

// AppService 暴露给前端的应用级信息。
type AppService struct{}

// Version 返回当前应用版本，显示在侧边栏底部。
func (a *AppService) Version() string {
	return "0.1.0"
}
