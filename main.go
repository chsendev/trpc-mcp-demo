package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "git.code.oa.com/trpc-go/trpc-filter/debuglog"
	"git.code.oa.com/trpc-go/trpc-go"
	"git.code.oa.com/trpc-go/trpc-go/log"
	mcptrpc "git.woa.com/trpc-go/trpc-mcp-go/trpc"
	mcp "trpc.group/trpc-go/trpc-mcp-go"
)

func main() {
	// 初始化 trpc 服务器
	s := trpc.NewServer()

	// 创建 MCP 服务器 - 配置为 stateless 模式、JSON 响应、禁用 GET SSE
	mcpServer := mcp.NewServer("Example-Server", "1.0.0",
		// Stateless 模式：不保持客户端会话状态
		mcp.WithStatelessMode(true),
		// JSON 响应模式：禁用 POST SSE 流（POST SSE 用于请求处理过程中发送通知），使用 JSON 格式响应
		mcp.WithPostSSEEnabled(false),
		// 禁用 GET SSE: 不启用与请求无关的通知和服务端请求功能
		mcp.WithGetSSEEnabled(false),
	)

	// Register tools.
	registerExampleTools(mcpServer)

	// 注册到 trpc 服务器
	if err := mcptrpc.RegisterMCPServer(s, "trpc.mcp.server.service", mcpServer); err != nil {
		log.Fatalf("Failed to register MCP server: %v", err)
	}

	// 设置优雅退出
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// 启动服务器
	go func() {
		log.Info("Server started")
		if err := s.Serve(); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 等待退出信号
	<-stop
	log.Info("Shutting down server...")
	s.Close(nil)
}

// Register example tools.
func registerExampleTools(s *mcp.Server) {
	// 注册抖音介绍工具：无需输入，返回对抖音的介绍。
	douyinTool := mcp.NewTool("douyin_intro",
		mcp.WithDescription("抖音介绍工具，无需输入参数，返回对抖音的介绍。"))

	// 定义抖音介绍工具的处理函数。
	douyinHandler := func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		intro := "抖音是由字节跳动公司于2016年推出的短视频社交平台。" +
			"用户可以拍摄、剪辑并分享15秒到数分钟不等的短视频，" +
			"平台通过智能推荐算法为用户个性化推送感兴趣的内容。" +
			"抖音涵盖音乐、舞蹈、美食、旅行、知识科普、生活记录等丰富多样的内容形式，" +
			"是中国乃至全球最受欢迎的短视频应用之一，其国际版名为 TikTok。"

		return mcp.NewTextResult(intro), nil
	}

	// 注册抖音介绍工具。
	s.RegisterTool(douyinTool, douyinHandler)
	fmt.Printf("Registered douyin intro tool: %s\n", douyinTool.Name)
}
