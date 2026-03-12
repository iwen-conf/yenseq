package main

import "log"

func main() {
	app, err := BuildApplication()
	if err != nil {
		log.Fatalf("构建应用失败(cloudpsi): %v", err)
	}
	if err := app.Run(); err != nil {
		log.Fatalf("应用运行失败(cloudpsi): %v", err)
	}
}
