package main

import (
	"context"
	"time"

	"dubbo.apache.org/dubbo-go/v3/config"
	_ "dubbo.apache.org/dubbo-go/v3/imports"
	hessian "github.com/apache/dubbo-go-hessian2"
	"github.com/dubbogo/gost/log/logger"
)

var (
	userProvider = &UserProvider{}
)

func main() {
	hessian.RegisterJavaEnum(Gender(MAN))
	hessian.RegisterJavaEnum(Gender(WOMAN))
	hessian.RegisterPOJO(&User{})

	config.SetConsumerService(userProvider)
	if err := config.Load(config.WithPath("../conf/dubbo.yaml")); err != nil {
		panic(err)
	}

	for i := range 100 {
		reqUser := &User{}
		reqUser.ID = "003"
		time.Sleep(2 * time.Second)
		start := time.Now()
		user, err := userProvider.GetUser(context.TODO(), reqUser)
		if err != nil {
			panic(err)
		}
		duration := time.Since(start)
		logger.Infof("=== Call %d ===", i)
		logger.Infof("Success after %s: %s", duration.String(), user)
	}
}
