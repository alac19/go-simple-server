package main // 声明这是一个可执行程序的 main 包

import (
	"fmt"
	"net/http" // 提供 HTTP 服务器功能
	"sync"
)

var (
	visitCount int
	mux        sync.Mutex
)

// 定义一个处理函数，当有人访问网站时调用这个函数
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// w 是写给浏览器的响应对象
	// r 是浏览器发来的请求对象（这里没用到）
	mux.Lock()
	defer mux.Unlock()
	visitCount++
	count := visitCount

	fmt.Fprintf(w, "Hello, 这是你的第 %d 次访问！", count)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // 设置 HTTP 状态码为 200 OK
	fmt.Fprintf(w, "OK")
}

func main() {
	// 告诉服务器：当有人访问根路径"/"时，使用helloHandler函数来处理
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Server starting at http://localhost:8080")

	// 启动服务器，监听8080端口
	http.ListenAndServe(":8080", nil) // 第二个参数 nil 表示使用默认的路由器（即上面注册的 HandleFunc）
}
