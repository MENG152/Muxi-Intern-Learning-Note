# TCP连接
- TCP 连接不是一条固定物理线路。数据包在网络中可能经过不同路由器，甚至走不同路径。所谓“连接”，本质上是：双方内核维护的连接状态 + 四元组 + 序号/窗口等参数 + TCP 协议规则。
- 在编程中，我们常说“建立一个 TCP 连接”，实际是调用 socket、connect、accept 等系统调用，让操作系统内核创建并维护这条逻辑连接。
- TCP连接依赖网络来工作，但连接本身是端系统之间的逻辑通道和状态，不是网络本身。

# 友好网址和真实地址的区别
- 友好网址是“对外展示的门牌号”，真实地址是“服务器内部实际找到资源或处理请求的坐标“。
- 友好网址通过路由、重写、反向代理等机制映射到真实地址，从而兼顾可读性、安全性和实现灵活性。

# 映射和网址映射
- 映射是”按某种规则，把输入对应到输出“
- 网址映射就是”把用户请求的网址，按规则对应到服务器内部真实地址或处理程序“

# http请求包（浏览器信息）
我们先来看看 Request 包的结构，Request 包分为 3 部分，第一部分叫 Request line（请求行）, 第二部分叫 Request header（请求头）, 第三部分是 body（主体）。header 和 body 之间有个空行，请求包的例子所示:
```
GET /domains/example/ HTTP/1.1      // 请求行: 请求方法 请求 URI HTTP 协议/协议版本
Host：www.iana.org               // 服务端的主机名
User-Agent：Mozilla/5.0 (Windows NT 6.1) AppleWebKit/537.4 (KHTML, like Gecko) Chrome/22.0.1229.94 Safari/537.4          // 浏览器信息
Accept：text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8  // 客户端能接收的 mine
Accept-Encoding：gzip,deflate,sdch       // 是否支持流压缩
Accept-Charset：UTF-8,*;q=0.5        // 客户端字符编码集
// 空行,用于分割请求头和消息体
// 消息体,请求资源参数,例如 POST 传递的参数
```

## 请求体
在 HTTP 请求中，请求体（Request Body）就是用来“装真正货物”的地方。

如果你把一次 HTTP 请求想象成寄快递，那么：

· URL（网址）：是快递地址（你要寄到哪个接口）。
· Method（GET/POST）：是快递方式（是上门取件还是你亲自送）。
· Header（请求头）：是快递单上的附加信息（比如保价多少、是否易碎、你的通行证 Token）。
· Body（请求体）：就是快递箱里真正装的东西。

结合你目前写的代码，请求体里到底是什么？

请求体里装的东西，完全取决于请求头（Header）里的 Content-Type。

因为你现在测试用的是 Apifox 或者 Postman 发送 JSON，所以在你的场景下：

1. 它是一串 JSON 字符串

当你在 Apifox 里填了：

```json
{
  "username": "admin",
  "password": "123"
}
```

在 Go 语言接收到的 r.Body 里，其实就是一长串纯文本格式的 JSON 字节流。你的代码 json.NewDecoder(r.Body).Decode(&newUser) 就是把这一串文本，像倒豆子一样，倒进你定义好的 newUser 结构体里。

2. 它也可能是表单数据（如果你换了测试工具）

如果前端不是用 JSON，而是用老式的 HTML 表单提交，那么请求体里装的就是用 & 连起来的键值对：
username=admin&password=123
这时候，你就不能用 JSON 解析器了，得用 r.ParseForm()。

3. 它也可能是上传的文件（图片、视频）

如果你以后写了一个“上传头像”的功能，请求体里装的就是一坨纯粹的二进制数据（图片的真实内容）。这时候你需要用 multipart/form-data 来解析。

4. 它可能是空的（最常见于 GET 请求）

注意：GET 请求通常是没有请求体（Body）的！
当你打开浏览器，在地址栏敲下回车，或者你用代码发一个 http.Get() 时，数据通常是拼接在 URL 后面的（比如 ?username=admin），这类请求的 r.Body 里面什么都没有（或者叫空流）。

---

⚠️ 新手避坑：请求体（Body）是一次性的！

在 Go 语言中，r.Body 是一个 io.ReadCloser 类型（你可以把它理解为一根单向流动的管子）。
这根管子，你只能读一次。读完之后它就空了。
如果你在中间件里（比如鉴权时）调用了 json.NewDecoder(r.Body).Decode() 读了一次，那等请求走到真正的 Handler 时，再去读 r.Body 就是空的了。

(你现在的代码没遇到这个问题，因为你的中间件是从 Header 里拿 Token 的，没有动 Body。在实际开发中，如果中间件必须读 Body 来验证某些数据，读完必须用 io.ReadAll 存起来再重新塞回去。)

自己动手验证一下

你可以写一个极度简单的测试接口，打印出 r.Body 里的原始内容：

```go
http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
    // 用 io.ReadAll 把请求体里的原始数据全部读出来
    bodyBytes, _ := io.ReadAll(r.Body) 
    // 转成字符串打印在控制台
    fmt.Println("收到的原始请求体是：", string(bodyBytes)) 
})
```

然后你通过 Apifox 给它发一条 JSON 数据，看看终端里打印出来的长什么样，你瞬间就全懂了！

## http.Request 里面包含了什么
在 Go 语言中，r 是 *http.Request（HTTP 请求）的缩写。它就像是一个巨大的快递包裹，客户端发来的所有东西都在这里面。

你在代码里看到的 r.Method 只是这个包裹上贴的“快递单类型（GET/POST）”。除了它，r 里面其实包含了极其丰富的信息。

结合你目前学过的内容和实际开发，最常用的几个核心部分如下：

1. r.URL（请求的网址信息）

这是客户端访问的路径和参数。

· 如果请求是 http://localhost:8080/api/user/info?name=admin&age=18
· 那么 r.URL.Path 就是 /api/user/info（路径）
· r.URL.Query().Get("name") 就能拿到 "admin"（URL 参数）

2. r.Header（请求头信息）

这里面装的是客户端的“附加说明”或“通行证”。你在前面写的鉴权中间件就用了它。

· r.Header.Get("Authorization")：拿 Token。
· r.Header.Get("Content-Type")：看前端传的是 JSON 还是表单。
· r.Header.Get("User-Agent")：能拿到用户用的是什么浏览器（比如 Chrome、微信内置浏览器）。

3. r.Body（请求体）

这里面装的是真正的“货物”。

· 你在第 104 行代码 json.NewDecoder(r.Body) 就是拆开这个包裹，把里面 JSON 格式的数据倒进 req 变量里。
· 注意：这就是为什么只能解码一次的原因，拆开看过了，包裹就空了。

4. r.Host（主机名）

比如 r.Host 的值可能是 localhost:8080 或者 api.mywebsite.com。如果你要写多域名共用的服务，会用到它。

5. r.RemoteAddr（客户端 IP 地址）

你想知道是谁在登录？

· r.RemoteAddr 可能是 127.0.0.1:56789（前边是 IP，后边是随机分配的端口）。
· 在实际开发中，你可以用它来做 IP 黑名单 或者 防暴力破解（记录登录失败的 IP）。

6. r.Context()（上下文）

这是一个非常高级但极其重要的内置字段。它主要用来处理超时取消。比如客户端网断了，或者用户取消了请求，你可以通过 r.Context() 立刻知道并中止后端的数据库查询，节省服务器资源。（目前你只要知道有这个东西就行）。

---

💡 怎么自己查看 r 里到底有啥？

1. 在 VSCode 里：按住 Ctrl（Mac 是 Cmd）键，然后用鼠标点击代码里的 r *http.Request 或者 http.Request。VSCode 就会打开这个结构体的源码，你能看到里面几十个字段，全都是客户端发来的各种信息！
2. 自己打印：你可以在代码里写一句 fmt.Printf("%+v\n", r)，把整个对象打印在终端里，然后随便发个请求，看看终端里吐出来的长串内容，那就是 r 的全部秘密。

结合你的代码来看：
你完美地用到了 r.Method 限制请求方法，用 r.Body 读取数据，用 r.Header 拿 Token。这套组合拳下来，你已经掌握了 r 最核心的 80% 的用法了！

# HTTP定义的请求方法
- GET        查
- POST      增
- PUT        改
- DELETE   删

## GET 和 POST 的区别
- GET 提交的数据大小有限制（因为浏览器对 URL 的长度有限制），而 POST 方法提交的数据没有限制。
- GET 方式提交数据，会带来安全问题，比如一个登录页面，通过 GET 方式提交数据时，用户名和密码将出现在 URL 上，如果页面可以被缓存或者其他人可以访问这台机器，就可以从历史记录获得该用户的账号和密码。

# HTTP 响应包（服务器信息）
```
HTTP/1.1 200 OK                     // 状态行
Server: nginx/1.0.8                 // 服务器使用的 WEB 软件名及版本
Date: Tue, 30 Oct 2012 04:14:25 GMT     // 发送时间
Content-Type: text/html             // 服务器发送信息的类型
Transfer-Encoding: chunked          // 表示发送 HTTP 包是分段发的
Connection: keep-alive              // 保持连接状态
Content-Length: 90                  // 主体内容长度
// 空行 用来分割消息头和主体
<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Transitional//EN"... // 消息体
```

Response 包中的第一行叫做状态行，由 HTTP 协议版本号， 状态码， 状态消息三部分组成。

状态码用来告诉 HTTP 客户端，HTTP 服务器是否产生了预期的 Response。HTTP/1.1 协议中定义了 5 类状态码， 状态码由三位数字组成，第一个数字定义了响应的类别

1XX 提示信息 - 表示请求已被成功接收，继续处理
2XX 成功 - 表示请求已被成功接收，理解，接受
3XX 重定向 - 要完成请求必须进行更进一步的处理
4XX 客户端错误 - 请求有语法错误或请求无法实现
5XX 服务器端错误 - 服务器未能实现合法的请求

# HTML CSS 和 JS
结合你之前了解的 HTML（网页骨架），我们先来澄清一个概念：严格来说，CSS 不叫脚本，它叫“样式表”；只有 JS（JavaScript）才叫脚本。

在网页开发中，HTML、CSS 和 JS 被称为“前端三剑客”，它们的分工非常明确：

一、 概念介绍

1. CSS（Cascading Style Sheets，层叠样式表）

· 它是干什么的：负责网页的“长相”和“排版”。
· 比喻：如果 HTML 是建房子的钢筋水泥（骨架），那 CSS 就是装修（刷什么颜色的墙、家具摆在哪里）。
· 例子：让文字变成红色、让图片居中显示、设置按钮点击时有阴影效果，这些都是 CSS 干的。

2. JS / JavaScript（脚本）

· 它是干什么的：负责网页的“行为”和“逻辑”。
· 比喻：它是房子的水电和智能家居。你按一下开关（点击按钮），灯就亮了（弹出窗口）；或者它能实时从服务器拉取最新的数据更新到页面上。
· 为什么叫“脚本”：脚本语言通常不需要编译，浏览器拿到代码后可以直接一行行解释执行，用来控制网页的动态交互。

---

二、 图片里这段话在讲什么？

这段话的核心是在解释一个非常经典的问题：“为什么我只在浏览器里输入了一个网址，网络面板里却出现了那么多条请求？”

结合图片内容，这段话讲了以下三个层次：

1. 现象：一个 URL，多个资源请求

你在地址栏输入一个网址（比如 www.qq.com），按回车。你只发起了1 个请求，但在浏览器的开发者工具（F12）左侧，你会看到密密麻麻几十个甚至上百个请求（图片、CSS、JS 文件等）。图片里提到，这些文件统称为“静态文件”，后端语言（如 Go）有专门的处理方式。

2. 原因：浏览器“顺藤摸瓜”自动发起的

为什么会有那么多请求？因为服务器第一次返回给你的，通常只有 HTML 代码（纯文本）。

· 服务器说：“这是网页的骨架，拿去吧。”
· 浏览器拿到 HTML 后，开始从上往下读（解析 DOM）。
· 当浏览器读到 <`link href="style.css">（CSS链接）、<script src="app.js">（JS链接）或者 <img src="logo.png">（图片）时，浏览器就会自己（自动地）再去向服务器发起额外的 HTTP 请求，把这些资源下载下来。
· 等所有资源都下载完毕，浏览器把它们拼装在一起（渲染），你才能看到一个完整的、漂漂亮亮的网页。

3. 优化：怎么让网页加载更快？

图片最后一段提到了网页性能优化的经典手段：减少 HTTP 请求次数。
既然每下载一个外部文件（CSS、JS）都要经历一次 HTTP 请求（也就是之前说的：要排队、要等待、要占用带宽），那请求越多，网页加载就越慢。

· 怎么优化？ 把多个小 CSS 文件合并成一个大 CSS 文件；把多个小 JS 文件合并成一个大 JS 文件。
· 目的：请求次数变少了，服务器（比如你截图里的 Go 服务器）处理请求的压力就小了，用户打开网页的速度也就变快了。

总结

这段话描述了浏览器渲染网页的真实过程：HTML 是“图纸”，浏览器是“包工头”。包工头拿到图纸后，发现图纸上写着需要灯泡（JS）、墙纸（CSS）和家具（图片），于是包工头就会自己派人去（发起新的 HTTP 请求）把这些材料买回来，最后组装成完整的房子给你看。


# http 包建立 Web服务器
```
package main

import (
    "fmt"
    "net/http"
    "strings"
    "log"
)

func sayhelloName(w http.ResponseWriter, r *http.Request) {
    r.ParseForm()  // 解析参数，默认是不会解析的
    fmt.Println(r.Form)  // 这些信息是输出到服务器端的打印信息
    fmt.Println("path", r.URL.Path)
    fmt.Println("scheme", r.URL.Scheme)
    fmt.Println(r.Form["url_long"])
    for k, v := range r.Form {
        fmt.Println("key:", k)
        fmt.Println("val:", strings.Join(v, ""))
    }
    fmt.Fprintf(w, "Hello astaxie!") // 这个写入到 w 的是输出到客户端的
}

func main() {
    http.HandleFunc("/", sayhelloName) // 设置访问的路由
    err := http.ListenAndServe(":9090", nil) // 设置监听的端口
    if err != nil {
        log.Fatal("ListenAndServe: ", err)
    }
}

```

# %q
- %v 或 %s：只输出内容。比如 Accept-Encoding。
- %q：输出内容 + 引号 + 转义。比如 "Accept-Encoding"。
- 在写日志、调试接口或者生成类似 JSON/Go 代码片段的字符串时，%q 是最好用的格式化符号。

# go 项目
## 为什么要初始化GO项目
- 无法使用第三方库
- go.mod 记录了这个项目依赖了哪些第三方库，以及具体是哪个版本
- go.sum 记录这些库的“防伪验证码”（哈希值），确保下载的代码没被人串改过
- 可以进行模块化引用 （import "user-management/controller"）
## 命令
Ctrl+~ 打开终端
- go mod init 无空格的英文项目名     完成初始化操作
- go get 网址     下载安装代码包及其依赖 （在网址前加上-u可以将包更新到最新版本，但不要滥用）
- go mod tidy     自动下载缺的；自动删除多余的；生成 go.sum

# map
在 Go 语言中，map 是一种“键值对”（Key-Value）集合，类似于其他语言里的“字典（Dictionary）”或“哈希表（HashMap）”。

为了让你秒懂，你可以把它想象成现实生活中的一本新华字典或者一个储物柜：

· Key（键）：你要查的拼音或者储物柜的号码牌。
· Value（值）：拼音对应的汉字解释，或者储物柜里放的东西。
· 通过 Key，你可以瞬间（O(1) 时间复杂度）找到对应的 Value，不需要像数组那样从头翻到尾。

结合你截图里的代码来看：

```go
userDB = make(map[string]User)
```

这句话的意思是：创建一个名字叫 userDB 的 map。

· [string] 是键（Key）的类型：说明你只能用字符串去找东西（比如用用户名 "张三"）。
· User 是值（Value）的类型：说明找到之后，里面装的是一个 User 结构体（包含 ID、密码、昵称等）。

当你写完这句后，你就可以这样操作它：

```go
// 1. 存数据（把 User 塞进储物柜）
userDB["张三"] = User{ID: 1, Username: "张三", Password: "123"}

// 2. 取数据（用钥匙开柜门）
zhangsan := userDB["张三"]
```

Go 语言中 Map 的 4 个核心操作（必背）：

1. 创建（初始化）
必须用 make。如果你只写 var m map[string]int，它是一个 nil map，往里面存数据会直接报错（panic）。

```go
m := make(map[string]int)
```

2. 赋值

```go
m["苹果"] = 5 // 苹果的数量是 5
```

3. 取值（Go 的特殊语法）
在 Go 里，如果你查一个不存在的 Key，它不会报错，而是返回该类型的“零值”（比如 int 返回 0，string 返回空字符串）。这就很容易产生 Bug：你不知道到底是这个 key 存在且值为 0，还是这个 key 根本不存在。
所以 Go 提供了一个“双返回值”语法：

```go
value, exists := m["香蕉"] 
// exists 是 bool 类型。如果存在，exists 为 true；不存在为 false。
```

(你之后的“注册”功能，就是用这个 exists 来判断用户名是否已被注册！)

4. 删除
用内置的 delete 函数。

```go
delete(m, "苹果") // 把苹果从字典里删掉
```

---

⚠️ 新手必踩的两个“大坑”：

第一大坑：Map 是无序的！
你存进去的顺序是 A、B、C，但当你用 for k, v := range m 遍历它的时候，出来的顺序可能是 C、A、B，完全随机。如果你需要按顺序打印，必须先把 Key 拿出来放到一个切片（Slice）里，对切片排序后再遍历。

第二大坑：并发不安全（这就是你截图里为什么要加锁的原因）
Go 的 map 不支持多个人同时写。如果两个用户同时点击“注册”，你的服务器同时去修改 userDB，Go 程序会直接崩溃退出，并报错 fatal error: concurrent map writes。
解决办法：就像你代码里写的那样，操作 map 之前用 sync.RWMutex（读写锁）把它锁起来，用完再解锁。

总结

map 是 Go 里面最常用的数据结构之一，用来做查找、去重、缓存简直无敌。你之后的 Swagger 接口返回的 JSON，底层结构其实也就是各种 Key-Value 的集合。多用几次你就熟能生巧了。

# 网站出现404的原因
这是一个非常经典的“新手坑”！你觉得代码没问题，浏览器却给你报 404（找不到页面）。

别慌，通常是因为请求的方式不对，或者访问的路径不对。我用原生 net/http 写的那段代码，有几个特殊设定，我帮你排查一下：

原因一：你直接访问了根路径 http://localhost:8080/

在代码的 main 函数里，我们只注册了具体的接口路径：

· /api/register
· /api/login
· /api/user/info
· /api/user/update

我们没有写 http.HandleFunc("/", ...)。所以，如果你直接在浏览器输入 http://localhost:8080 或者 http://localhost:8080/，服务器当然不知道你要干嘛，只能返回 404。

原因二：你用浏览器直接访问了登录接口（最常见的原因！）

很多新手会直接在浏览器地址栏输入 http://localhost:8080/api/login 来测试。

· 问题所在：你在浏览器地址栏回车，发起的是 GET 请求。但是我的 LoginHandler 代码里写了：
  ```go
  if r.Method != http.MethodPost {
      sendJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "仅支持 POST"})
      return
  }
  ```
  虽然理论上这应该返回 405 Method Not Allowed，但在某些原生配置下，或者如果你的代码没写全，浏览器可能直接显示 404。浏览器无法方便地发送 POST 请求和 JSON Body。

原因三：代码没保存或运行了旧的程序

你在 VSCode 改了代码，但忘记按 Ctrl+S 保存，或者终端里运行的是之前一个报错退出的版本，或者你同时开了好几个终端，跑的是以前写的空服务。

---

🚀 正确的测试姿势（请按这个步骤来）

第一步：确认服务真的跑起来了
看你的 VSCode 终端，有没有打印出 Server is running on http://localhost:8080 ...。如果没有，说明代码报错了，没启动成功。

第二步：使用 Apifox / Postman 测试（千万别用浏览器）

1. 测试注册：
   · 方法选 POST
   · 地址填 http://localhost:8080/api/register
   · Body 选 JSON (raw, JSON)，填入：
     ```json
     {
       "username": "admin",
       "password": "123",
       "nickname": "管理员"
     }
     ```
   · 点击发送，看是不是返回 {"message": "注册成功"}。
2. 测试登录：
   · 方法选 POST
   · 地址填 http://localhost:8080/api/login
   · Body 选 JSON，填入：
     ```json
     {
       "username": "admin",
       "password": "123"
     }
     ```
   · 点击发送，看是不是返回了一个 Token。

第三步：如果一定要用浏览器测试
你可以临时在代码里加一个专门给浏览器看的测试接口。在 main.go 的 main 函数里加上这一句：

```go
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("服务器正常运行中！请用 Apifox 测试 API 接口。"))
})
```

然后重新运行，你在浏览器访问 http://localhost:8080/ 就能看到这句话了。

---

💡 排查小技巧：
如果你在 Apifox 里测试依然 404，请检查：

1. URL 拼写有没有错（比如多拼了斜杠 /api//login，或者少拼了 /api）。
2. 终端里如果报错 panic: listen tcp :8080: bind: address already in use，说明你之前跑的程序没关掉。在终端里按 Ctrl+C 关掉，或者重启 VSCode。

你可以把你访问的完整 URL 和方式（浏览器还是 Apifox）告诉我，我帮你精准定位！