package main

import "dubbo.apache.org/dubbo-go/v3/config"

func main() {
	// 初始化对应的配置文件
	if err := config.Load(config.WithPath("server/conf/dubbo.yaml")); err != nil {
		panic(err)
	}
}
