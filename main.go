package main // 声明这是一个可执行程序的 main 包

import (
	"fmt"
	"net/http" // 提供 HTTP 服务器功能
	"sync"
)

type Counter struct {
	value int
	mu    sync.Mutex
}

func (c *Counter) Inc() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
	return c.value
}

// 获取当前值
func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// 在 main 中创建实例
var globalCounter = &Counter{}

// 定义一个处理函数，当有人访问网站时调用这个函数
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// w 是写给浏览器的响应对象
	// r 是浏览器发来的请求对象（这里没用到）
	// fmt.Println("请求路径:", r.URL.Path)

	count := globalCounter.Inc()

	fmt.Fprintf(w, "Hello, 这是你的第 %d 次访问！", count)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK) // 设置 HTTP 状态码为 200 OK
	fmt.Fprintf(w, "OK")
}

func faviconHandler(w http.ResponseWriter, r *http.Request) {
	// 返回 204 表示成功但无内容，浏览器不会显示错误
	w.WriteHeader(http.StatusNoContent)
}

// 返回纯数字的计数器值
func countHandler(w http.ResponseWriter, r *http.Request) {
	count := globalCounter.Value()

	fmt.Fprintf(w, "%d", count)
}

func main() {
	// 告诉服务器：当有人访问根路径"/"时，使用helloHandler函数来处理
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/favicon.ico", faviconHandler) // 专门处理图标请求
	http.HandleFunc("/count", countHandler)

	fmt.Println("Server starting at http://localhost:8080")

	// 启动服务器，监听8080端口
	http.ListenAndServe(":8080", nil) // 第二个参数 nil 表示使用默认的路由器（即上面注册的 HandleFunc）
}
