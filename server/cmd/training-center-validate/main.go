package main

import (
	"fmt"
	"os"

	trainingservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/training_center/service"
)

func main() {
	if err := trainingservice.ValidateAllContent(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("培训中心资料校验通过：%d 场课程\n", len(trainingservice.ListCourses()))
}
