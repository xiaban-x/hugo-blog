package main

import (
	"fmt"
	"log"
	"time"

	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
)

var (
	// 数据库文件路径
	dbPath string = "./ip2region.xdb"
	ipBuff []byte
)

func init() {
	var err error
	// 尝试加载数据库文件
	ipBuff, err = xdb.LoadContentFromFile(dbPath)
	if err != nil {
		log.Printf("加载数据库数据失败 `%s`: %s\n", dbPath, err)
		// 提示用户下载数据库文件
		log.Println("请从以下地址下载 ip2region.xdb 数据库文件并放在项目根目录:")
		log.Println("https://github.com/lionsoul2014/ip2region/raw/master/data/ip2region.xdb")
		return
	}
	log.Println("数据库加载成功")
}

func main() {
	// 检查数据库是否加载成功
	if len(ipBuff) == 0 {
		log.Println("数据库未加载成功，无法进行 IP 查询")
		return
	}

	// 创建搜索器
	searcher, err := xdb.NewWithBuffer(nil, ipBuff)
	if err != nil {
		log.Printf("创建 searcher 失败: %s\n", err.Error())
		return
	}
	defer searcher.Close()

	// 测试 IP 地址
	testIPs := []string{
		"111.128.0.0", // 中国北京移动
		"8.8.8.8",     // 美国
		"114.114.114.114", // 中国江苏南京
	}

	for _, ip := range testIPs {
		startTime := time.Now()
		region, err := searcher.SearchByStr(ip)
		if err != nil {
			log.Printf("查询 IP 失败(%s): %s\n", ip, err)
			continue
		}
		fmt.Printf("IP: %s, 属地: %s, 耗时: %s\n", ip, region, time.Since(startTime))
	}
}
