// mq 模块负责订单相关的消息队列监听服务
package mq

import (
	"flag"
	"looklook/apps/order/cmd/mq/internal/config"
	"looklook/apps/order/cmd/mq/internal/listen"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
)

// configFile 命令行参数，用于指定配置文件路径
// 默认值为"etc/order.yaml"
var configFile = flag.String("f", "etc/order.yaml", "Specify the config file")

// main 程序入口函数，启动消息队列监听服务
func main() {
	// 解析命令行参数（读取-f指定的配置文件路径）
	flag.Parse()
	// 初始化配置对象
	var c config.Config

	// 从配置文件加载配置（路径由configFile参数指定）
	conf.MustLoad(*configFile, &c)

	// 执行配置的初始化操作（如数据库连接、客户端初始化等）
	if err := c.SetUp(); err != nil {
		panic(err) // 配置初始化失败时终止程序
	}

	// 创建服务组用于管理多个服务（支持统一启动/停止）
	serviceGroup := service.NewServiceGroup()
	defer serviceGroup.Stop() // 程序退出时自动停止所有服务

	// 遍历获取所有消息队列监听器并添加到服务组
	for _, mq := range listen.Mqs(c) {
		serviceGroup.Add(mq) // 将每个监听器注册到服务组
	}

	// 启动服务组中的所有消息队列监听服务
	serviceGroup.Start()

}
