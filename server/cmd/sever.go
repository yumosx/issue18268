package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dubbo.apache.org/dubbo-go/v3/config"
	_ "dubbo.apache.org/dubbo-go/v3/imports"
	hessian "github.com/apache/dubbo-go-hessian2"
	"github.com/dubbogo/gost/log/logger"
)

var survivalTimeout = int(3e9)

func main() {
	hessian.RegisterJavaEnum(Gender(MAN))
	hessian.RegisterJavaEnum(Gender(WOMAN))
	hessian.RegisterPOJO(&User{})
	config.SetProviderService(&UserProvider{})
	config.SetProviderService(&UserProvider1{})
	config.SetProviderService(&UserProvider2{})
	config.SetProviderService(&ComplexProvider{})
	config.SetProviderService(&WrapperArrayClassProvider{})
	if err := config.Load(config.WithPath("../conf/dubbo.yaml")); err != nil {
		panic(err)
	}
	initSignal()
}
func initSignal() {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGHUP, syscall.SIGQUIT, syscall.SIGTERM)
	for {
		sig := <-signals
		logger.Infof("get signal %s", sig.String())
		switch sig {
		case syscall.SIGHUP:
		default:
			time.AfterFunc(time.Duration(survivalTimeout), func() {
				logger.Warnf("app exit now by force...")
				os.Exit(1)
			})
			fmt.Println("provider app exit now...")
			return
		}
	}
}
