package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

// 数据库文件路径
var dbPath string = "./ip2region.xdb"

// 全局搜索器实例
var searcher *xdb.Searcher

// 初始化搜索器
func initSearcher() {
	var err error
	// 尝试加载数据库文件
	ipBuff, err := xdb.LoadContentFromFile(dbPath)
	if err != nil {
		log.Printf("加载数据库数据失败 `%s`: %s\n", dbPath, err)
		return
	}

	// 创建搜索器
	searcher, err = xdb.NewWithBuffer(nil, ipBuff)
	if err != nil {
		log.Printf("创建 searcher 失败: %s\n", err.Error())
		return
	}

	log.Println("搜索器初始化成功")
}

// IP 属地查询结果结构
type IPInfo struct {
	IP     string `json:"ip"`
	Region string `json:"region"`
	Error  string `json:"error,omitempty"`
}

// 处理 IP 属地查询请求
func handleIPQuery(w http.ResponseWriter, r *http.Request) {
	// 设置响应头
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// 获取 IP 参数
	ip := r.URL.Query().Get("ip")
	if ip == "" {
		// 如果没有提供 IP，尝试从请求中获取客户端 IP
		ip = getClientIP(r)
	}

	// 检查 IP 是否为空
	if ip == "" {
		json.NewEncoder(w).Encode(IPInfo{
			Error: "未提供 IP 地址",
		})
		return
	}

	// 检查搜索器是否初始化
	if searcher == nil {
		json.NewEncoder(w).Encode(IPInfo{
			IP:    ip,
			Error: "搜索器未初始化，请检查数据库文件",
		})
		return
	}

	// 查询 IP 属地
	region, err := searcher.SearchByStr(ip)
	if err != nil {
		json.NewEncoder(w).Encode(IPInfo{
			IP:    ip,
			Error: err.Error(),
		})
		return
	}

	// 返回查询结果
	json.NewEncoder(w).Encode(IPInfo{
		IP:     ip,
		Region: region,
	})
}

// 获取客户端 IP
func getClientIP(r *http.Request) string {
	// 尝试从 X-Forwarded-For 头获取
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	// 尝试从 X-Real-IP 头获取
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// 从请求的 RemoteAddr 获取
	return strings.Split(r.RemoteAddr, ":")[0]
}

// 启动 HTTP 服务器
func startServer() {
	// 初始化搜索器
	initSearcher()

	// 注册路由
	http.HandleFunc("/api/ip", handleIPQuery)

	// 启动服务器
	addr := ":8080"
	log.Printf("服务器启动在 http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func main() {
	// 启动 HTTP 服务器
	startServer()
}
