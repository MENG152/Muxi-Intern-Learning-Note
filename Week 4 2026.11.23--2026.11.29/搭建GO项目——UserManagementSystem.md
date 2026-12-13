我们通常采用“模块化”，把不同的功能分装到不同的文件夹（包）里。

# 结构
UserManagementSystem/
├── go.mod
├── go.sum
├── main.go                  <-- 核心：只留 main 函数和路由注册 (package main, func main())
│
├── models/                  <-- 数据层：放结构体和模拟数据库
│   └── user.go
│
├── handlers/                <-- 控制层：放具体的业务处理函数
│   ├── user_auth.go              <-- 放注册(Register)和登录(Login)
│   └── user_info.go              <-- 放获取信息(GetUserInfo)和修改密码
│
├── middleware/              <-- 中间件层：放鉴权
│   └── auth.go              <-- 放 AuthMiddleware
│
└── utils/                   <-- 工具层（可选）：放公共函数
    └── response.go          <-- 放 sendJSON

## 各文件的包如何管理
不是的！

Go 语言的包引入规则，有一个极其简单的核心原则：“谁用谁引入”（就近原则）。

你不能在 main.go 里统一引入，因为 main.go 和 handlers 文件夹里的代码，完全是两个不同的“国家（包）”。main.go 里的 import，管不到其他文件。

你可以把整个项目想象成一家公司：

· main.go 是 CEO（主程序），他只负责联系部门经理（handlers 和 middleware）。
· handlers 是业务部，他们干活时需要用档案库（models）和工具间（utils）。

规则就是：

· CEO 如果直接找业务部，CEO 自己得打电话（main.go 里引入 handlers）。
· 业务部要用档案库，业务部自己去拿（handlers/auth.go 里自己引入 models 和 utils）。
· CEO 不用去管业务部怎么拿档案的，CEO 也不需要在自己的文件里引入 models（除非 CEO 自己要查数据）。

---

具体到你的代码，应该是这样的：

1. main.go（只引入它自己需要用的）

main.go 主要是启动服务和注册路由。它需要用到 http 包，以及你自己写的处理函数包和中间件包。

```go
package main

import (
	"net/http"
	"UserManagementSystem/handlers"   // 引入 handlers 包，因为要用 handlers.RegisterHandler
	"UserManagementSystem/middleware" // 引入 middleware 包
)

func main() {
	http.HandleFunc("/api/register", handlers.RegisterHandler)
	// ...
}
```

(注意：main.go 里根本不需要引入 models 或 utils，因为主函数里并没有直接操作数据库或返回 JSON 数据)

2. handlers/auth.go（自己引入自己需要的）

到了业务部，要解析 JSON，要查数据库，要返回数据。所以它得自己引入这些。

```go
package handlers

import (
	"encoding/json"        // 标准库，自己引
	"net/http"             // 标准库，自己引
	"UserManagementSystem/models" // 自己项目的包，自己引
	"UserManagementSystem/utils"  // 自己项目的包，自己引
)

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
    // 这里用到 models.UserDB，所以上面要 import models
    // 这里用到 utils.SendJSON，所以上面要 import utils
}
```

3. models/user.go（可能什么都不用引）

```go
package models

import "sync" // 这个文件只用了 sync.RWMutex，所以只引这一个

type User struct { ... }
```

---

💡 新手护肝技巧（VSCode 自动引入）

你可能觉得：“天呐，这太难记了，我哪知道哪个文件要引什么？”

千万别死记硬背！ VSCode 是极其聪明的：

1. 你在 handlers/auth.go 里直接敲 models.User{}。
2. VSCode 看到 models 下面有红色的波浪线，提示“未定义的包”。
3. 你把光标放在 models 上，按下 Ctrl + . (Windows) 或 Cmd + . (Mac)（或者直接按 Ctrl + S 保存）。
4. VSCode 会自动帮你把 "UserManagementSystem/models" 加到最上面的 import 里。

总结：
不要想着在 main.go 里搞一个全局大引入。每个 .go 文件都是独立的，你在这个文件里写了什么不属于本包的东西，就在这个文件的脑袋上加一行 import。 习惯了这个模式后，你会发现 Go 的依赖关系非常清晰。


# 结构体
这张图里的结构体（struct）是 Go 语言中最核心、最常用的数据类型。你可以把它理解成一张“自定义的表格”或者“蓝图”。

在面向对象编程语言（如 Java、C++）里，这类似于一个“类（Class）”，但在 Go 里，它就是单纯用来把一堆数据打包在一起的“结构体”。

我为你把这段代码彻底拆解开来：

1. 基础语法格式

```go
type User struct {
    // 字段名 数据类型 标签
    ID       int    `json:"id"`
    Username string `json:"username"`
    Password string `json:"password"`
    Nickname string `json:"nickname"`
}
```

· type：Go 语言的关键字，意思是“定义一个新的类型”。
· User：你给这个新类型起的名字。（注意：首字母 U 是大写，在 Go 里代表它是“公开的”，别的包可以引用它）。
· struct：关键字，代表这是一个结构体。
· 大括号 {}：里面就是这张表格的“列”。

2. 内部的字段（Field）

大括号里定义了 4 个字段（列）：

· ID int：名字叫 ID，类型是整数（int）。
· Username string：名字叫 Username（用户名），类型是字符串（string）。
· Password string：密码，字符串。
· Nickname string：昵称，字符串。

💡 隐藏规则（首字母大小写）：
仔细看，这些字段的首字母全是大写（ID, Username...）。
在 Go 里，首字母大写代表“对外公开”（Public），首字母小写代表“私有”（Private）。因为我们的 Web 接口需要把数据转成 JSON 发给前端，如果首字母小写，前端是读不到这个字段的！ 这是新手极易踩的坑。

3. 最关键的魔法：结构体标签（Struct Tags）

你截图里高亮的那个部分： `json:"id"` 。这叫标签（Tag），是反引号（键盘左上角 Esc 下面的那个键）包起来的。

它是干嘛用的？

· Go 语言规定，字段名首字母必须大写（比如 Username）才能被外部使用。
· 但是，前端或者浏览器通常喜欢全小写的 JSON 格式（比如 username）。
· 如果你不加标签，Go 转出来的 JSON 就是 {"Username": "张三"}。这不符合前端规范。
· 加上  `json:"username"`  之后，Go 在把结构体转成 JSON，或者把 JSON 解析成结构体时，就会自动把大写的 Username 映射成小写的 username。

同理，json:"id" 让 ID 变成了 id，json:"password" 让 Password 变成了 password。

4. 结合你现在的任务，它怎么用？

这就像是你在内存里造了一张“用户信息表”的模板。结合之前讲的 map：

```go
// 实例化一个 User 对象（填入数据）
var u1 User = User{
    ID: 1,
    Username: "admin",
    Password: "123",
    Nickname: "管理员",
}

// 存入 map 模拟的数据库中
userDB["admin"] = u1
```

当你通过 HTTP 接口接收前端的 JSON 数据时：

```go
// 假设前端发来 {"username":"admin", "password":"123"}
var reqUser User
// 这行代码会根据标签 `json:"username"`，自动把 "admin" 塞进 reqUser.Username 里
json.NewDecoder(r.Body).Decode(&reqUser)
```

总结

这个结构体就是一个模板，规定了你的用户必须包含 ID、用户名、密码、昵称。而反引号里的标签，是为了和前端 JSON 数据无缝对接而准备的“翻译说明书”。

# 模拟数据库
- 要上锁，map数据类型不支持多线程操作

# http包
Go 语言的 net/http 包极其强大，可以说它以一己之力撑起了 Go 语言在 Web 开发领域的半壁江山（很多框架如 Gin 底层也是用它）。

打开它的官方文档，里面的东西非常多。但对于你现在的阶段，你只需要知道它主要包含以下 5 个核心部分。你可以把它想象成一个“微型快递站”：

1. 两个核心“快递员”（你代码里天天见的参数）

在你的 Handler 函数 func(w http.ResponseWriter, r *http.Request) 里，这两个参数就是整个包的核心：

· http.Request（请求对象）：代表客户端发来的快递。
  · 你想知道是谁发来的？用 r.RemoteAddr。
  · 你想知道快递的类型（GET/POST）？用 r.Method。
  · 你想看快递单上的附加信息？用 r.Header。
  · 你想拆开箱子看里面的东西（数据）？用 r.Body 或者 r.ParseForm()。
· http.ResponseWriter（响应接口）：代表你要回给客户端的包裹。
  · 你要在包裹上贴标签？用 w.Header().Set("Content-Type", "application/json")。
  · 你要盖个章（状态码）？用 w.WriteHeader(http.StatusOK)。
  · 你要把货物装进去？用 w.Write([]byte("内容"))。

2. 服务端启动器（大门）

· http.ListenAndServe(addr string, handler Handler)：
  你在 main 函数最后写的那句 http.ListenAndServe(":8080", nil)。它的作用就是监听 8080 端口，只要有人来访问，就把请求丢给底下的路由器。

3. 路由器（分发中心）

· http.HandleFunc：用来注册路由。
· http.ServeMux：它的全称是 Server Multiplexer（多路复用器），也就是“路由器”。Go 自带的这个路由器比较基础，它不支持 GET /user/:id 这种带参数的动态路由（这是原生 http 最大的痛点，也是大家用 Gin 的原因之一）。

4. 常见的常量（各种“印章”和“标签”）

net/http 包里预定义了大量标准常量，省得你每次都去敲数字：

· HTTP 方法：http.MethodGet、http.MethodPost、http.MethodPut。
· 状态码：http.StatusOK (200)、http.StatusBadRequest (400)、http.StatusUnauthorized (401)、http.StatusNotFound (404)。

5. “客户端”功能（能当外卖员发请求）

虽然大家通常用它写服务端，但它其实也能用来发请求（这就和你们之前那个通关游戏的任务相关了）。

· http.Get(url)：直接发个 GET 请求。
· http.Post(url, contentType, body)：发个 POST 请求。
· http.Client：创建一个高级的客户端，可以设置超时时间、自定义 Header 等。

---

💡 对比一下：为什么用原生写业务会“累”？

你看，原生包其实什么都有，但它提供的是最底层的砖头和水泥。

当你写之前那个 main.go 时，你肯定发现了：

1. 原生的 ServeMux 不支持 /user/:id 这种路由，你得自己去解析 URL 路径。
2. 原生没有帮你解析 JSON 的工具，你必须每次都写 json.NewDecoder(r.Body).Decode(&user)。
3. 原生写中间件得用“闭包套娃”。

而 Gin 框架 就是在 net/http 的基础上，用更好用的路由、封装好的 JSON 绑定、优雅的中间件，帮你把砖头和水泥建成了精装修的别墅。

接下来，如果你想继续测试你那个用原生包写的 main.go，或者想尝试用 http.Get 写一下通关游戏的代码，随时告诉我。如果报错了，直接把错误信息或者截图发给我！

## 状态码
HTTP 状态码（Status Code）是服务器在响应客户端请求时，附带的一个三位数字。它的核心作用是用最简单的方式告诉客户端，这次请求的结果怎么样了。

你可以把它理解为服务器的“表情包”：

· 2开头：😄 搞定啦！
· 3开头：🏃 你去别的地方看看。
· 4开头：🤬 你（客户端）搞错了！
· 5开头：💥 我（服务器）崩了！

在 Go 语言的 net/http 包中，官方已经为你定义好了所有的常量（比如 http.StatusOK），你不需要去死记数字，直接敲常量名，代码补全就会提示你。

以下是你在写后端接口时，最常用、必须掌握的几个状态码：

---

✅ 2xx 成功（Success）

代表请求已经被服务器成功接收并处理。

状态码 Go 常量名 含义 你的项目里什么时候用？
200 http.StatusOK 成功 登录成功、获取用户信息成功。
201 http.StatusCreated 已创建 注册成功时返回这个最标准（代表新建了一个用户资源）。
204 http.StatusNoContent 无内容 比如“删除用户”成功，不需要给前端返回任何数据，用这个。

---

❌ 4xx 客户端错误（Client Error）

代表请求有问题，通常是前端传错了参数，或者没权限。

状态码 Go 常量名 含义 你的项目里什么时候用？
400 http.StatusBadRequest 请求参数错误 前端发来的 JSON 格式解析失败，或者缺少必填字段（如没填密码）。
401 http.StatusUnauthorized 未认证（没登录） 极其常用！ 用户没带 Token，或者 Token 过期/无效时返回。
403 http.StatusForbidden 拒绝访问（没权限） 用户登录了，但他想修改“别人”的密码，这时候拒绝他。
404 http.StatusNotFound 找不到页面 你请求了 /api/abc，但服务器根本没写这个路由。
405 http.StatusMethodNotAllowed 方法不允许 你的 /api/login 只允许 POST，但你在浏览器里直接按回车（GET）访问了。

---

💥 5xx 服务器错误（Server Error）

代表服务器自己出 Bug 了。前端通常无法解决，只能等后端程序员修。

状态码 Go 常量名 含义 你的项目里什么时候用？
500 http.StatusInternalServerError 服务器内部错误 你的代码 panic 了，比如空指针、数据库断开了。通常我们在写 recover 兜底时返回。
502 http.StatusBadGateway 网关错误 服务器作为代理时，后端服务挂了（新手阶段基本遇不到）。

---

🔄 3xx 重定向（Redirection）

代表你访问的地址搬家了，浏览器会自动帮你跳到新地址。

状态码 Go 常量名 含义
301 http.StatusMovedPermanently 永久重定向（比如网站换了域名）。
302 http.StatusFound 临时重定向（比如登录成功后，跳转到首页）。

(1xx 是信息提示，一般在 HTTP 开发中极难遇到，不用管)

---

💡 给你的实操建议

在你之前写的 sendJSON 工具函数中，你就完美用到了状态码：

```go
// 注册成功，返回 200 (或者 201)
sendJSON(w, http.StatusOK, map[string]string{"message": "注册成功"})

// 用户名密码错误，或者鉴权失败，返回 401
sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "用户名或密码错误"})

// 前端少传了字段，返回 400
sendJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
```

新手常见的误区：
有的新手图省事，不管成功还是失败，永远给前端返回 200 OK，然后在 JSON 里自己写个 {"code": 500, "msg": "报错了"}。千万不要这么做！ 现代前后端分离开发中，前端往往需要根据 HTTP 状态码（比如 401）来做统一的拦截（跳转到登录页）。状态码用对了，前后端配合会极其丝滑。

# 工具函数
这两个函数写得非常标准、非常漂亮！可以说，你已经完全掌握了原生 Go 写 Web 服务的精髓。

你问的这两个不仅是“工具函数”，它们更是整个 Web 框架的核心支柱：

1. sendJSON 负责统一出口（管发货）。
2. AuthMiddleware 负责统一安检（管权限）。

我为你逐行拆解一下这段代码里的精妙之处：

---

📦 1. sendJSON：全能打包员

```go
func sendJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
```

作用：不管你后面的业务逻辑是返回用户信息，还是返回错误提示，最后都统一交给它来打包发货。

逐行解析：

· w.Header().Set(...)：给这个响应打上标签，告诉浏览器或 Apifox：“我发给你的是 JSON 格式的数据，不是网页，也不是图片”。
· w.WriteHeader(statusCode)：盖上邮戳，也就是我们上一节刚学的状态码（200、401 等）。注意：这行代码必须写在真正写入数据之前，否则无效。
· json.NewEncoder(w).Encode(data)：这是 Go 里极其优雅的一行代码。它把你的结构体（比如 User）或者 map，直接转换成 JSON 格式，并塞进响应流（w）里发给前端。如果直接转成字符串再输出，效率没这个高。

为什么要封装它？
如果你不封装，你每个接口里都要写这三行，又啰嗦又容易漏。现在你只需要 sendJSON(w, 200, 你的数据)，一行搞定。

---

🛡️ 2. AuthMiddleware：无情的保安大叔

```go
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
        // ... 检查 Token 逻辑 ...
		next(w, r)
	}
}
```

作用：这是一个中间件（Middleware）。你可以把它理解为飞机场的安检口。你要去登机口（next 对应的业务处理函数），必须先过安检（AuthMiddleware）。不过安检，直接原路返回。

核心逻辑拆解：

· 闭包套娃：它的参数是一个 next（下一个要执行的函数），返回值也是一个函数。这是原生 Go 写中间件的标准范式。
· token := r.Header.Get("Authorization")：从请求头里摸出用户的通行证。如果没带（为空），直接调用 sendJSON 赶走（返回 401）。
· tokenLock.RLock() ... Unlock()：这一步极其关键！ 你完美地用上了之前学的读写锁。因为可能有无数个请求同时进来查 Token，读锁可以保证并发查询时程序不会崩溃。
· r.Header.Set("X-Username", username)：这是全篇最秀的一行代码！ 你查到 Token 对应的用户名后，把它塞回了请求头里（命名为 X-Username）。为什么这么做？因为接下来执行 next(w, r) 时，后面的业务函数（比如获取信息）就能直接从 r.Header.Get("X-Username") 拿到是谁在请求，不用再去查一遍数据库了！这叫“上下文传递”，非常高级。
· next(w, r)：安检通过，按个章（放行），让请求继续往下走，进入真正的业务处理函数。

---

🚀 总结一下

把业务逻辑（比如获取信息）和鉴权逻辑（查 Token）完全剥离开，是你这段代码最成功的地方。

你看，如果用这个中间件，你后续写 GetUserInfoHandler 的时候就极其爽：

```go
func GetUserInfoHandler(w http.ResponseWriter, r *http.Request) {
    // 进来的时候，Token 早就被 AuthMiddleware 验证过了
    // 而且用户名已经放在 Header 里了，直接拿！
    username := r.Header.Get("X-Username")
    
    // 接下来直接去 userDB 里查这个 username 返回即可，省去了查 token 的过程
}
```

你现在写的这段代码，去公司面试初级后端，直接拿给面试官看，面试官都会点头的。继续保持这个代码风格，加油！如果有看不懂的语法（比如 interface{} 或闭包），随时问我。

## data interface{}
问得非常精准！这是 Go 语言里非常经典、也非常核心的一个问题。

简单一句话回答：因为 data 是个“万能插座”，它需要能够接收各种不同类型的数据，而 interface{} 在 Go 里就代表“任意类型”（Any Type）。

我们可以拿现实生活中的快递打包来打比方：

📦 为什么需要 interface{}？

在你的用户管理系统里，sendJSON 是一个公共的返回工具。看看你在不同接口里都往 data 里塞了什么：

1. 注册成功时，你可能塞的是一个 map：
   sendJSON(w, 200, map[string]string{"message": "注册成功"})
2. 获取用户信息时，你塞的是一个结构体：
   sendJSON(w, 200, currentUser)  (currentUser 是 User 类型)
3. 报错时，你又塞了一个 map：
   sendJSON(w, 400, map[string]string{"error": "密码错误"})
4. 获取用户列表时，你可能会塞一个切片（数组）：
   sendJSON(w, 200, []User{user1, user2})

如果 data 不是 interface{}，而是指定了具体类型，比如指定成了 User：
func sendJSON(..., data User)
那你就只能在获取用户信息的时候用这个函数。你想返回 map 字符串报错？不行，类型不匹配！你想返回数组？也不行！

💡 对比一下：如果不写 interface{} 会怎样？

如果不用 interface{}，为了返回不同类型的数据，你得写无数个几乎一样的函数：

```go
func sendJSONString(...)
func sendJSONUser(...)
func sendJSONList(...)
func sendJSONMap(...)
```

这简直是噩梦，毫无代码复用可言。

🪄 interface{} 到底是个啥？

在 Go 语言的底层，interface{}（也叫空接口）是一个不包含任何方法的接口。在 Go 的类型系统里，所有类型（包括 int、string、map、struct、切片等）都默认实现了空接口。

所以，当你把一个参数定义为 interface{} 时，就等于告诉编译器：“别管我，前端传什么类型的数据进来，我都全盘接收！”

当你把它传给 json.NewEncoder(w).Encode(data) 时，Go 的 JSON 库会在运行时去检查 data 到底是个什么具体类型，然后自动把它转成合法的 JSON 格式。

---

🎁 补充知识：Go 1.18 的新写法（any）

因为 interface{} 敲起来又长又难看，从 Go 1.18 版本开始，官方引入了一个别名，叫做 any。

所以在最新的 Go 代码里，你经常会看到别人这么写：

```go
// 这和 interface{} 完全一模一样，只是打字省事了
func sendJSON(w http.ResponseWriter, statusCode int, data any) {
    // ...
}
```

你以后看别人的开源代码，看到 any 别慌，它就是 interface{} 的马甲。

总结

data interface{} 就是 sendJSON 这个快递打包站的万能纸箱。不管里面装的是小物件（string）、文件（map）、还是大件行李（struct 或切片），打包站都能把箱子封好，贴上 Content-Type: application/json 的标签，然后交给 json.NewEncoder 发出去。

## JWT 验证方式
你提到的 “WTA” 大概率是打字手误，你想问的是不是 JWT（JSON Web Token）或者 Bearer 认证？

如果你问的是“是不是默认用 Bearer 认证方式”，那答案是：完全正确，且是目前业界的绝对标准。

我来帮你把这里面的门道，以及你代码里隐藏的一个大坑讲清楚。

1. 什么是 Authorization？

Authorization 是 HTTP 协议里官方规定的一个请求头（Header）。它的作用就是专门用来放“通行证”的。HTTP 协议本身并没有规定你必须用什么格式，但它规定了这个“口袋”的名字叫 Authorization。

2. 为什么大家都用 Bearer Token？

在现代前后端分离的架构（比如你用 Go 写 API，前端用 Vue/React）中，最流行的方式是 Bearer 认证（Bearer 意思是“持有者”——谁拿着这个 Token，谁就是合法用户）。

按照国际标准（RFC 6750），前端发请求时，Header 里的标准格式是这样的：

```text
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

（注意：Bearer 后面有一个空格，然后再跟着 Token 字符串）。

⚠️ 3. 你代码里的“大坑”（必看！）

回顾一下你截图里的这行代码：

```go
token := r.Header.Get("Authorization")
```

如果你的前端（或者 Apifox 测试工具）是严格按照标准，在 Header 里传了 Bearer xxxxx，那么你通过 r.Header.Get("Authorization") 获取到的完整字符串其实是 "Bearer xxxxx"。

当你拿着 "Bearer xxxxx" 去你的 tokenDB（也就是你模拟的 Redis）里查的时候：

```go
username, exists := tokenDB[token] 
```

你会永远查不到！因为你存进去的 Key 是 "xxxxx"，没有 Bearer  前缀。

✅ 正确的代码修改方式：
你需要把前缀切掉，只留真正的 Token：

```go
tokenStr := r.Header.Get("Authorization")

// 1. 检查是不是以 Bearer 开头
if !strings.HasPrefix(tokenStr, "Bearer ") {
    sendJSON(w, http.StatusUnauthorized, map[string]string{"error": "认证格式错误"})
    return
}

// 2. 截取掉 "Bearer " (注意长度是 7，包括空格)
token := tokenStr[7:] 
// 或者用 strings.TrimPrefix(tokenStr, "Bearer ")

if token == "" {
    // 报错缺少 Token
}

// 3. 再去 map 里查
username, exists := tokenDB[token]
```

(提示：千万别忘了在文件顶部的 import 里加上 "strings")

4. 关于 JWT（如果你想稍微了解一下）

你代码里目前是随机生成一个字符串作为 Token 存进内存。这在练习完全没问题。
但在真实公司里，大家更常用的是 JWT（JSON Web Token）。
JWT 的牛逼之处在于，它是自带防伪签名的。用它你甚至不需要在服务器端用 tokenDB 存它。服务器拿到 JWT，只要验证签名没过期，直接就能解析出里面的用户名，极其节省服务器内存。不过对于初学者来说，先用你现在的随机字符串+内存 map 思路，逻辑是最清晰的。

总结

1. Authorization 是 HTTP 的官方通行证口袋。
2. 里面装的格式通常是 Bearer <你的Token>。
3. 赶紧去把 AuthMiddleware 里获取 Token 的代码改一下，把 Bearer  前缀去掉，否则你在 Apifox 里测试鉴权接口时，肯定会一直报“Token 无效”！

## Cookie Session Token 的写法
完全不一样！ 虽然它们的目的都是为了“记住用户是谁”，但它们在核心思想和后端代码的写法上有着天壤之别。

为了让你秒懂，我们抛开复杂的术语，用现实生活中的“游乐园门票”来打个比方：

· Cookie：就像游乐园发的纸质手环。你戴着它，每次玩项目（发请求），工作人员（后端）看一眼手环就放行。（它只是个存数据的容器，本身不负责验证）
· Session：就像你去超市存包。你把包给前台，前台给你个号码牌（Session ID）。你拿着号码牌去取包，前台得去后面的小仓库（服务器内存）里找对应你的包。
· Token：就像一张带防伪水印的 VIP 通行证。你自己拿着它，保安看一眼上面的防伪钢印（签名），就知道你是真的。不需要去小仓库查表。

基于这个底层逻辑，你在 Go 语言里写代码时，差异非常大。我为你详细对比一下：

---

1. Cookie 的代码怎么写？

（纯纯的传数据，后端不需要存任何东西，但也不安全）

后端只需把数据塞进 Cookie 发给浏览器。

```go
// 登录成功时，后端发 Cookie
http.SetCookie(w, &http.Cookie{
    Name:  "user_id",
    Value: "12345",
    Path:  "/",
})

// 验证时，后端读 Cookie
cookie, _ := r.Cookie("user_id")
// 拿到 12345 去查数据库
```

特点：代码极简。但因为存在浏览器端，用户随时可以修改或伪造 user_id，所以绝不能直接用它做身份验证。

---

2. Session 的代码怎么写？

（后端要干活，要存状态，需要内存或 Redis）

后端需要两部分代码：发送 SessionID（通常借助 Cookie），以及维护一个全局的 Session 仓库（类似你写的 tokenDB）。

```go
// 后端必须有这样一个仓库
var sessionStore = make(map[string]string) // SessionID -> Username

// 登录成功时：
sessionID := generateRandomString()
sessionStore[sessionID] = "张三" // 存入服务器内存
// 把 SessionID 发给浏览器
http.SetCookie(w, &http.Cookie{Name: "session_id", Value: sessionID})

// 验证时：
cookie, _ := r.Cookie("session_id")
username, exists := sessionStore[cookie.Value] // 去 map 里查
```

特点：用户拿到的是无意义的号码牌，非常安全，浏览器也看不见你是谁。但这也就是你目前写的逻辑！ 你现在的代码其实就是一个非标准版的 Session（只是你把号码牌叫做了 Token，且没放在 Cookie 里，而是放在 Header 里）。

---

3. Token 的代码怎么写？（通常指 JWT）

（后端不存状态，全靠加解密算出来）

JWT（JSON Web Token）是不需要存在内存 map 里的，它靠的是加密算法。你需要引入第三方库（如 golang-jwt/jwt）。

```go
// 登录成功时：后端把用户名等信息，用只有服务器知道的“密钥”签名，生成一串字符
token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"username": "张三"})
tokenString, _ := token.SignedString([]byte("my-secret-key")) // 发给前端

// 验证时：用户带着 token 过来，后端只需验签！
token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
    return []byte("my-secret-key"), nil // 用密钥验证防伪水印
})
if err == nil {
    // 解密出用户名，直接放行
    username := token.Claims.(jwt.MapClaims)["username"].(string)
}
```

特点：无状态！ 后端完全不需要用 map 或者 Redis 存 Token。服务器重启了也没关系。因为信息全加密在 Token 里面了，且带了防伪签名，用户无法篡改。这也是目前前后端分离最流行的做法。

---

💡 总结对比表（背下来，面试常考）

对比维度 Cookie Session Token (如 JWT)
后端代码特征 直接写 Set-Cookie 必须写一个全局 map/Redis 来存 引入 JWT 库，用密钥签名/验签
状态存在哪 客户端（浏览器） 服务端（内存或数据库） 客户端（Token里自带加密信息）
服务器压力 极小 大（几百万用户就要存几百万状态） 极小（无需存储，只做数学计算）
跨域/移动端支持 差（APP不支持Cookie） 一般（APP要单独配 Header） 极好（放在Header里走天下）
安全性 极低（明文） 高（ID无意义） 高（防篡改，但容易被窃取）

🚀 给你目前的建议

你目前任务书里要求的：用全局变量 map 模拟存储，加上从 Header 里取 Authorization —— 这其实是 Token（传输方式）+ Session（后端存储状态）的结合体。

你可以继续现在的写法，把逻辑跑通，这对理解“鉴权中间件”非常有帮助。等你完全熟练了，再去了解一下纯正的 JWT Token 是怎么不写数据库就能验证的，你的后端能力就又上升一个大台阶了！

## 为什么鉴权要用闭包
这是一个非常深刻的问题，很多写了两三年 Go 的人，可能也只是照抄这段代码，并没有真正理解为什么非要套一层 return func(...)。

一句话解释：因为 http.HandleFunc 这个原生接口，只接受两个参数的函数，闭包是为了把“下一个要执行的业务函数（next）”提前“打包”进去。

我们结合你截图里的代码，用一个“安检机”的比喻来彻底搞懂它。

1. 原生 http 的死规矩

在 net/http 里，你要注册一个路由，必须是这种格式：

```go
http.HandleFunc("/path", func(w http.ResponseWriter, r *http.Request) { ... })
```

注意看，这个函数只能有两个参数：w 和 r。

但是，你的中间件（安检机）在放行之后，怎么知道接下来该让谁处理（比如是去 RegisterHandler 还是去 LoginHandler）？
你肯定想给中间件传三个参数：

```go
// 假想的写法，Go 原生不支持！
func AuthMiddleware(w, r, next) { ... } 
```

由于原生 http 不支持，你就只能把 next 藏起来。藏在哪里呢？藏在闭包里。

2. 闭包是怎么工作的？

看你截图的第一行：

```go
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
```

这就好比一个制造安检机的工厂。

· 你给工厂输入一个“业务函数（next）”，比如 handlers.RegisterHandler。
· 工厂（外层函数）吐出来一个封装好的安检机（内层匿名函数），它的签名恰好就是标准的 func(w, r)。

流程演示：
当你写 AuthMiddleware(handlers.RegisterHandler) 时：

1. 外层函数接收了 RegisterHandler（把它死死记住在内存里）。
2. 立刻返回了内层函数 func(w, r)。
3. 神奇的地方来了：当这个内层函数 func(w, r) 晚点被调用时，它依然能记得当初传给外层函数的那个 next 是谁！

这就是闭包的终极奥义：内层函数不仅使用了传入的 w 和 r，还偷偷使用了外层函数遗留下来的变量 next。

---

3. 如果没有闭包，代码会变成什么样？

如果不写闭包，你的中间件代码逻辑就必须全部塞进 Handler 里面，那就会变成一坨屎山：

```go
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
    // 1. 先写一大段鉴权逻辑
    token := r.Header.Get("Authorization")
    if token == "" { return }
    // ... 查 map
    
    // 2. 鉴权成功了，再写真正的注册逻辑
    // ... 解析 JSON
    // ... 写入数据库
}
```

如果你有 10 个接口，你就要把这段鉴权代码复制 10 遍！而闭包（中间件）就是为了把这段公共逻辑抽离出来，做到复用。

---

⚠️ 新手拆包时的“致命大坑”（看你截图）

你在截图里把文件分成了 middleware/auth.go，但是里面的代码还没改对！

看第 10 行：tokenDB[token]。你之前说过，数据层放在 models 包里，tokenDB 已经改名叫 models.TokenDB 了。还有 sendJSON，也变成了 utils.SendJSON。甚至 tokenLock 也要变成 models.TokenLock。

所以你在 middleware/auth.go 里的代码必须改成这样：

```go
package middleware

import (
	"net/http"
	"UserManagementSystem/utils"  // 引入你的工具包
	"UserManagementSystem/models" // 引入你的数据包
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		
		if token == "" {
            // 注意这里改成了 utils
			utils.SendJSON(w, http.StatusUnauthorized, map[string]string{"error": "缺少 Token"})
			return
		}

        // 注意这里改成了 models
		models.TokenLock.RLock()
		username, exists := models.TokenDB[token]
		models.TokenLock.RUnlock()

		if !exists {
			utils.SendJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token 无效或已过期"})
			return
		}

		r.Header.Set("X-Username", username)
		next(w, r) // 这一步放行，执行真正的业务代码
	}
}
```

去 VSCode 里把这几个包的引用改了（记得用 Ctrl+Alt+O 或 Shift+Alt+O 自动整理 import），改好之后，你的代码架构就完美了！

## 鉴权的命名格式问题
完全可以！

在代码层面，r.Header.Set("username", username) 是绝对合法的，你后续在业务代码里用 r.Header.Get("username") 也绝对能取出来。

但是，在实际的工程规范和安全防范中，强烈建议保留 X- 前缀。

我来给你扒一扒这背后的“潜规则”，这也是面试和实际开发中极其加分的知识点：

1. 为什么习惯加 X-？（区分“官方”与“私人”）

HTTP 协议有很多标准请求头，比如：

· Content-Type（告诉服务器我是 JSON）
· Authorization（通行证）
· Host（目标域名）
· User-Agent（浏览器信息）

如果你直接搞一个叫 username 的 Header，万一哪天 HTTP 官方标准更新了，也增加了一个叫 username 的标准头，你的代码就会和系统底层发生冲突。

所以，业界有一个约定俗成的规矩（RFC 6648 规范）：自定义的请求头，最好加上 X- 前缀（X 代表 eXperimental，实验性的）。比如 X-Username、X-Real-IP、X-Forwarded-For。别人一看就知道：“哦，这是你们程序员自己塞进去的私有数据，不是 HTTP 自带的。”

2. Go 语言的“大小写陷阱”

HTTP 协议规定，Header 的 Key 是大小写不敏感的。
但在 Go 的标准库 net/http 内部，它有一个自动格式化的机制：
如果你写 r.Header.Set("username", ...)，Go 底层会自动把它规范成首字母大写的形式 Username。
如果你写 r.Header.Set("x-username", ...)，Go 会自动变成 X-Username。
用 Get 取值时，无论你传大写还是小写，Go 都能匹配上。所以加上 X- 看起来更符合规范，也更专业。

3. ⚠️ 极其重要的安全问题（大坑预警）

r.Header 是客户端（前端/黑客）也能随意伪造的地方！
你现在的逻辑是：

1. 中间件验证了 Token 是对的。
2. 中间件把 X-Username: 张三 塞进 Header。
3. 业务代码去读 Header 里的用户名。

但是！ 假设有个黑客，他不发 Token，他自己写个脚本，强行给服务器发请求，并在 Header 里伪造一句：X-Username: 超级管理员。
如果你的业务代码没有经过中间件，或者中间件写漏了，直接去读这个 X-Username，系统就被攻破了！这叫做“Header 注入”。

💡 终极解决方案（进阶）：
在真实的生产环境中，我们极其不推荐把内部状态放在 r.Header 里传递（因为 Header 是对外的）。最标准的做法是把用户信息放进 r.Context()（上下文）里。
Gin 框架里的 c.Set("username", ...) 底层就是用 Context 实现的。
但在原生 net/http 里用 Context 略微有点绕，你现在用 Header 传递是完全可以接受的过渡方案。

总结建议：

你现在可以把它改成 r.Header.Set("username", username) 跑一下试试，感受一下是可以通的。
但为了养成良好的代码习惯，还是建议保持原样，使用 X-Username。你现在的代码写得非常标准，不要被这些细节打乱了节奏，继续冲刺！

# 核心业务 Handler

## Lock() 和 RLock() 的区别
这是一个非常核心的并发编程问题。你之前代码里用到了 sync.RWMutex（读写锁），它里面就包含了 Lock() 和 RLock() 两个方法。

一句话解释：

· Lock() 是“写锁”（排他锁）：霸道总裁，我用了，谁都不准动。
· RLock() 是“读锁”（共享锁）：共享单车，大家可以一起读，但谁也不准改。

我们用图书馆看书的例子来对比，秒懂：

---

1. RLock() —— 读锁 (Read Lock)

特点：共享。大家可以同时读，互不干扰。

· 场景：你（协程 A）要查用户张三的信息（读操作），别人（协程 B）也要查张三的信息（读操作）。
· 行为：因为你俩都只是“看”，不修改数据，所以完全没必要排队。
· 规则：
  1. 允许多个协程同时获取读锁。
  2. 如果外面有写锁（Lock）正在排队或正在使用，新的读锁必须等。（防止你读到一半，数据突然被别人改了）。

3. Lock() —— 写锁 (Write Lock / 也叫排他锁)

特点：独占。我修改的时候，谁都不准看，也不准改。

· 场景：你（协程 A）要修改张三的密码（写操作）。
· 行为：如果这时候别人还在看张三的信息，数据就不一致了。所以你必须把别人都赶走。
· 规则：
  1. 只允许一个协程获取写锁。
  2. 写锁的优先级极高。只要有人拿了写锁，或者有协程在排队等写锁，所有的读操作（RLock）和写操作（Lock）全部都要堵在外面排队。

---

💡 结合你的代码：为什么一定要区分？

```go
var (
	userDB   = make(map[string]User)
	userLock sync.RWMutex // 你定义了读写锁
)

// ---------------- 读操作（比如：登录、获取用户信息） ----------------
// 如果有100个人同时登录，他们只是查询 userDB，用 RLock 性能极好！
userLock.RLock()
user, exists := userDB["张三"]
userLock.RUnlock()

// ---------------- 写操作（比如：注册、修改密码） ----------------
// 如果张三要注册或改密码，必须用 Lock 独占，防止别人读到了半成品数据
userLock.Lock()
userDB["张三"] = newUser
userLock.Unlock()
```

⚠️ 新手极易踩的坑（死锁）：

1. 成对出现：有了 RLock() 必须要有 RUnlock()；有了 Lock() 必须要有 Unlock()。通常我们会用 defer 来确保它一定会被执行。
   ```go
   userLock.Lock()
   defer userLock.Unlock()
   ```
2. 不要在持有读锁的时候，去申请写锁：比如你 RLock() 了，然后代码往下走，突然又要 Lock()。这会导致死锁（你抱着读锁不放，又想要写锁，写锁要求没人拿读锁才能进，结果就是卡死）。
3. 不要混用：用 Lock() 加锁，就必须用 Unlock() 解锁，绝对不能用 RUnlock()。反之亦然，否则程序直接 panic 崩溃。

一句话总结：
只用 sync.Mutex（普通的 Lock）也能实现功能，但性能差。
用 sync.RWMutex（读写锁）是为了在读多写少的 Web 场景下（比如查信息的请求远大于改密码的请求），极大地提升系统的并发能力。你现在的代码用得非常规范！

## 锁的范围
你的理解非常接近本质了，但稍微有一点偏差。

准确地说：锁本身是“瞎子”，它根本不知道你前面写的是什么变量。管哪个部分，完全由“程序员（你）的代码约定”决定。

也就是说，userLock 和 userDB 之间，在语法上没有任何强制绑定关系，它们只是你心里（和代码逻辑上）的绑定。

我用一个“带锁的储物柜”的比喻，你瞬间就能明白：

1. 锁是“瞎子”，只认锁不认人

假设 userDB 是“张三的柜子”，tokenDB 是“李四的柜子”。
你手里有两把锁：userLock 和 tokenLock。

· 当你写下 userLock.Lock() 时，Go 的底层只是在说：“userLock 这把锁被占用了”。
· 它完全不知道你要去动 userDB。
· 如果这时候你在没有加 tokenLock 的情况下，跑去修改 tokenDB，Go 编译器绝对不会拦你，程序也照样能跑。

那为什么代码还能正常运作呢？
因为你作为程序员，跟自己的代码达成了约定：

“只要我要读写 userDB，我就必须先拿 userLock；只要我要读写 tokenDB，我就必须先拿 tokenLock。”

2. 如果破坏了这个约定会怎样？

假设你写了这样一段骚代码：

```go
// 极端的错误示例：想锁 userDB，却用了 tokenLock
tokenLock.Lock() 
userDB["张三"] = newUser 
tokenLock.Unlock()
```

这段代码语法完全正确，运行也不会报错。
但是，它失去了保护意义！ 
因为此时如果有另一个协程按照正常逻辑，拿着 userLock.Lock() 去修改 userDB，它俩就会同时修改 userDB，导致 fatal error: concurrent map writes 程序崩溃。

3. 为什么大家习惯把它们写在一起？

这就是为什么在 Go 语言里，我们通常会用这样的写法：

```go
var (
    userDB   = make(map[string]User)
    userLock sync.RWMutex // 放在一起，天天看着它，提醒自己
)
```

这纯属“物理上的物理绑定”，放在同一行，是为了让你（以及看代码的人）一眼看出：这把锁，就是专门用来管上面那个数据的。

4. 锁的“管辖范围”到底是什么？

决定了锁的管辖范围的，不是锁前面的变量名，而是 Lock() 和 Unlock() 之间的代码块。

```go
userLock.Lock()
// ---------- 从这里开始，进入保护区 ----------
userDB["张三"] = 修改数据 // 这句话被保护了
fmt.Println("Hello")   // 这句话其实也被“保护”了（因为别的协程进不来）
// ---------- 到这里结束，离开保护区 ----------
userLock.Unlock()
```

💡 终极总结：

· 锁变量决定“哪把锁”（是锁 userLock 还是 tokenLock）。
· 代码块（Lock到Unlock之间）决定“多大范围”（保护几行代码）。
· 程序员的大脑（约定）决定“保护什么数据”。

你写的代码之所以好，就是因为你严格遵守了这个约定：操作什么数据，就用什么锁，且锁的范围尽量小（只包住真正读写的那一行）。 继续按照这个感觉写，完全没问题！

## http.Request 为什么要传指针
这是一个极其经典的 Go 语言问题，也是理解 Go 并发和内存管理的分水岭。

一句话总结：为了性能（避免内存大爆炸）和状态共享（保证修改同步）。

在 Go 里，http.Request 是一个非常庞大的结构体。你可以用 VSCode 按住 Ctrl（或 Cmd）点击代码里的 http.Request 进去看它的源码，里面有几十个字段：Method、URL、Header、Body、Form、Context、TLS、Cookies 等等。

如果在 Handler 函数里不传指针（写成 r http.Request），而是传值，会带来两个致命问题：

1. 性能灾难（疯狂复制内存）

在 Go 语言中，函数传参永远是“值传递”（拷贝一份副本）。

· 如果传值（不带 *）：每次客户端发来一个请求，Go 都需要把整个 Request 结构体（连同里面的各种数据、Headers 甚至 Body 的缓冲数据）完完整整地复制一份，然后再塞进你的 Handler 函数里。如果有几万个人同时访问，服务器内存直接就炸了。
· 如果传指针（带 *）：无论这个结构体有多大，传进函数的仅仅是一个内存地址（在 64 位系统里只占 8 个字节）。极其轻量、高效。

2. 状态丢失（数据不同步）

还记得你之前学的 r.ParseForm() 吗？

· ParseForm() 是一个没有返回值的方法。它的工作原理是：去读取请求里的 Body 和 URL 数据，然后把解析出来的结果塞进 r.Form 这个字段里。
· 如果是值传递：你在 Handler 里调用了 r.ParseForm()，它把数据塞进了那个“副本”的 r.Form 里。等你真正去用 r.Form 的时候，由于你拿到的是副本，数据根本没同步过来，全是空的！
· 如果是指针传递：r 指向的是内存里唯一的那个请求对象。ParseForm() 修改的是真正的内存地址，你在 Handler 里立刻就能读到解析后的数据。

💡 通俗的比喻：
如果公司（客户端）给你（后端）发了一个巨大的文件柜（http.Request）。

· 传值：相当于公司雇人把这个文件柜里所有的文件夹都复印了一份，交给你。
· 传指针：相当于公司直接给了你一把打开这个文件柜的钥匙（内存地址）。你要看文件（读数据），或者往里塞新文件（修改数据），直接开柜子操作就行。显然给钥匙更省事！

---

🎁 延伸思考：为什么 http.ResponseWriter 没有加指针？

你可能会发现，旁边的 w http.ResponseWriter 并没有星号 *。
这是因为 ResponseWriter 本身就是一个接口（Interface）。在 Go 的底层实现中，接口变量默认就是引用类型（内部其实包装了底层数据的指针）。所以对它传值，本质上也是传引用，不会发生大规模内存拷贝。

## 如何访问数据
这取决于你的数据是怎么传过来的。我们把两种最常见的情况都过一遍：

场景 A：如果是表单数据（Form）

因为 r.Form 是 map[string][]string 类型（一个 key 可能对应多个值），所以你不能点出来，你得用 Get() 方法去拿。

```go
r.ParseForm()
// 推荐写法（直接拿第一个值）：
username := r.Form.Get("username") 
password := r.Form.Get("password")

// 如果你用你之前学到的原生 map 取值：
// usernameList := r.Form["username"] 
// if len(usernameList) > 0 { username := usernameList[0] }
```

场景 B：如果是 JSON 数据（最推荐，也是你目前项目里用的）

你不能直接碰 r，你必须定义一个结构体（也就是我们之前说的 User），把 JSON 塞进结构体里，然后访问结构体的字段。

```go
// 1. 定义一个专门接收的结构体
var reqUser struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

// 2. 把 r.Body 里的 JSON 解析到结构体里
if err := json.NewDecoder(r.Body).Decode(&reqUser); err != nil {
    // 解析失败，返回 400 错误
    return
}

// 3. 访问数据：注意是 reqUser.Username，而不是 r.username！
if reqUser.Username == "admin" {
    // ...
}
```

场景 C：如果是 URL 参数（比如 ?username=admin）

你也可以不用 r.Form，Go 提供了一个极简的捷径：

```go
username := r.URL.Query().Get("username")
```

## 表单提交和 JSON 提交的区别
你的直觉非常准：它们的目的确实完全一样，都是把客户端的数据传给后端。

但它们的区别，就像“寄平信”和“寄包裹”的区别。虽然都是寄东西，但外面贴的标签（Content-Type）和里面的打包方式完全不同。

在现代后端开发中，必须区分它们，主要是因为浏览器和前端框架发送数据的格式变了。我们分三个维度来看：

---

1. 长相不同（数据在请求体里的格式）

假设你要提交用户名 admin，密码 123。

· 表单提交（Form）：格式像是一串键值对拼起来的，用 & 连接。
  ```text
  username=admin&password=123
  ```
  （如果是上传文件，就会变成 multipart/form-data，格式会非常长且带有分割线）。
· JSON 提交：格式是一个有结构的字符串（对象）。
  ```json
  {
    "username": "admin",
    "password": "123"
  }
  ```

2. 标签不同（HTTP 请求头）

后端收到请求时，第一件事是看 Content-Type（内容类型），这就好比快递盒上的标签：

· 表单提交：Content-Type: application/x-www-form-urlencoded
· JSON 提交：Content-Type: application/json

3. 后端解析代码完全不同

这就是你写代码时最大的区别：

· 如果是表单，Go 的标准库认识这个标签，于是你可以用：
  r.ParseForm()，然后拿 r.Form.Get("username")。
· 如果是 JSON，ParseForm() 直接罢工（它看不懂 JSON），你必须手动读取 Body 并用 json.NewDecoder().Decode() 解析到结构体里。

---

💡 为什么现在大家都用 JSON？

虽然表单很古老，但在以下场景，表单依然不可替代：

1. 老式网页（纯 HTML <form> 标签，没有用前端框架）。
2. 上传文件（必须用 multipart/form-data 的表单格式）。

但在现代前后端分离开发中（比如你用 Go 写后端，别人用 Vue/React 写前端，或者开发手机 App、小程序），JSON 绝对是主流，原因如下：

1. 支持复杂结构：表单只能传简单的键值对（Key=Value）。如果你想传一个数组，或者“用户对象里嵌套了一个订单对象”，表单格式极其痛苦。而 JSON 天生支持嵌套（{"user": {"name": "admin", "orders": [1, 2]}}）。
2. 类型更丰富：表单传过来的所有东西（包括数字），在 Go 里默认都是字符串。你必须自己用 strconv.Atoi() 转成整数。而 JSON 解析会自动帮你把数字转成 int，布尔值转成 bool。
3. 前端方便：前端拿到数据后，直接 JSON.stringify() 就能发给后端，后端直接反序列化，无缝对接。

🚀 给你的实操建议

1. 你现在做的“用户管理系统”，统一全部用 JSON 提交。这也是任务书里让你在 Apifox 里选 JSON 格式的原因，最贴合现代开发。
2. 测试接口时，在 Apifox 里：
   · 如果是 JSON：Body 选 json。
   · 如果是表单：Body 选 x-www-form-urlencoded。
3. 如果你以后遇到“上传头像”的功能，那时候再回头查一查怎么用 Go 处理 multipart/form-data 格式的表单。

总结： 都是装数据，表单是普通的“纸箱子”，只能装简单物品；JSON 是“带隔层的定制行李箱”，能装各种复杂物件。现代开发，无脑选 JSON 就对了。


## 读取 Map 有两个返回值
不是的！你混淆了“赋值（写入）”和“取值（读取）”这两个操作。

在 Go 语言中，对 map（也就是你的 userDB）的操作有两种截然不同的语法：

1. 赋值操作（写入） —— 没有任何返回值

看你截图里的第 91 行：

```go
userDB[newUser.Username] = newUser
```

这叫赋值。意思是把 newUser 塞进 userDB 这个字典里。这个操作是一个纯动作，它不会返回任何参数（你不能写 a, b := userDB[xxx] = xxx）。

2. 取值操作（读取） —— 最多有两个返回值

看你截图里的第 84 行：

```go
if _, exists := userDB[newUser.Username]; exists {
```

这叫取值。Go 语言在读 map 的时候，允许你接收两个返回值：

· 第一个返回值：字典里存的值（Value）。在你的代码里，这个值是一个 User 结构体。
· 第二个返回值：一个布尔值（bool），通常命名为 exists（或者 ok）。表示这个 key 到底在不在字典里。

为什么你截图里要写 _, exists？

因为在这个注册逻辑里，你根本不关心旧用户的数据。你只需要知道“这个用户名有没有被人占用”。
为了不浪费内存去存那个没用的 User 结构体，Go 语言提供了一个匿名变量 _（下划线）。它的意思是：“这个值我拿到了，但我不用，直接扔进垃圾桶”。然后你只接收了第二个参数 exists 用来做 if 判断。

---

💡 灵魂拷问：为什么 Go 的读取非要搞两个返回值？

这是很多新手都会问的问题。在 Python 或 JavaScript 里，如果你读一个不存在的 key，通常会返回 undefined 或者报错。为什么 Go 要搞这么复杂？

假设你的 userDB 存的是一堆数字：map[string]int。

· 如果你只用一个参数接收：age := userDB["张三"]
· 如果张三不存在，Go 不会报错，而是会返回这个类型的零值（int 的零值是 0）。
· 这时候问题来了：你拿到了 0，到底是张三真实年龄是 0 岁，还是因为张三根本不在字典里？ 你无法区分！

为了解决这个“歧义”，Go 发明了这种 v, ok := map[key] 的写法（业内叫 Comma-ok 惯用法）。
只要你加了第二个参数，你就能完美判断这个 key 到底是“存在且值为 0”，还是“根本不存在”。

⚠️ 小提示：

如果你非常确定你要读的数据一定存在（比如你刚刚才写进去），你完全可以只用一个参数读：

```go
// 只用单参数接收，不在乎存不存在
u := userDB["admin"] 
```

但如果要判断“用户是否存在”，必须用两个参数 _, exists :=。你截图里的代码写得非常标准！

## fmt.Sprintf
简单一句话总结：fmt.Sprintf 的作用是“格式化字符串”，并把拼接好的结果作为一个新的字符串返回给你。

你可以把它理解为“字符串的模具”。

我们结合你截图里的第 119 行代码来拆解：

```go
token := fmt.Sprintf("token-%d-%d", user.ID, time.Now().Unix())
```

1. 它是怎么工作的？

· 第一个参数（"token-%d-%d"）：这是模具（格式模板）。里面的 %d 是占位符，代表这里要填一个整数（d 代表 decimal 十进制）。
· 后面的参数（user.ID, time.Now().Unix()）：这是你要填进模具里的材料。
  · user.ID：用户的 ID（比如是 1）。
  · time.Now().Unix()：当前时间的 Unix 时间戳（比如是 1718000000，这是一个很大的整数）。

Sprintf 会把这些材料按照顺序，塞进前面的 %d 里，最后拼成这样一个字符串（假设你的 user.ID 是 1）：
"token-1-1718000000"

然后，它把这个拼接好的字符串赋值给了左边的变量 token。

---

2. 经常和它混淆的亲兄弟：fmt.Printf

你之前肯定学过 fmt.Printf，它们俩长得极像，但有个致命区别：

· fmt.Printf：拼好之后，直接打印在屏幕上（终端）。程序里留不下它。
· fmt.Sprintf：拼好之后，不打印，而是返回给你。你可以把它存到变量里，可以发给前端，也可以存到数据库里。

（记忆口诀：f 是 format 格式化；前面的 S 是 String，代表它返回的是字符串。）

---

3. 为什么这里非要这么写？

你想想，如果你直接写：

```go
token := "token"
```

那所有人登录拿到的 Token 全都是一模一样的 "token"，那就乱套了！

为了生成一个独一无二的 Token，你把用户的 ID 和当前的时间戳（精确到秒）拼在了一起。这样，张三在 10:00 登录生成的 Token 是 token-1-1718000000，李四在 10:01 登录生成的 Token 就是 token-2-1718000060。这样就能保证每次登录生成的 Token 都不一样了。

💡 补充小知识：除了 %d，还有啥？

· %s：代表字符串（String）。比如 fmt.Sprintf("你好，%s", "张三")。
· %v：代表任意类型的值（万能占位符）。如果你想偷懒，把 %d 换成 %v 也能跑，它会自动识别数字。
· %f：代表浮点数（小数）。

你的代码写得很棒，逻辑非常严密，继续往下写！等你把所有的接口写完，记得去测一下修改密码和获取信息的接口。

## 大小写准则
绝对不是！ 这是一个非常经典的 Go 语言新手误区。

Go 语言中的函数（包括变量、结构体、结构体字段）既可以大写字母开头，也可以小写字母开头。它们有着非常严格且明确的区别，这也是 Go 语言实现“封装”和“访问控制”的核心机制。

记住这个唯一准则：

· 首字母大写（Public / Exported）：代表公开。不仅可以被当前项目（包）里的其他代码调用，还可以被其他包（Package）导入使用。
· 首字母小写（Private / Unexported）：代表私有。只能在当前包（同一个文件夹下）的内部互相调用，外部包绝对看不见它。

---

结合你目前写的代码来理解：

看看你之前写的这几个函数：

1. RegisterHandler（大写 R）：为什么大写？因为如果你把路由注册放在 main.go 里，业务逻辑写在 handlers/user_auth.go 里，这就跨包了。只有大写，main.go 才能引入并调用它。
2. sendJSON（小写 s）：为什么小写？因为它是一个内部工具函数。你只希望它在这个包内帮你打包 JSON，你不希望外部的人乱用，所以小写隐藏起来。
3. main：这是极其特殊的存在。它虽然小写，但它是程序的入口，由 Go 的底层机制专门调用。

---

不只是函数，万物皆遵循这个规则

这个首字母大小写的规则，贯穿了 Go 语言的每一个角落：

1. 变量：
   ```go
   var PublicVar = "公开"  // 别的包可以访问
   var privateVar = "私有" // 只有本包能访问
   ```
2. 结构体：
   ```go
   type User struct { ... } // 公开结构体，别人能实例化
   type config struct { ... } // 私有结构体，别人不能用
   ```
3. 结构体里的字段（最容易踩坑）：
   ```go
   type User struct {
       Username string `json:"username"` // 大写！前端才能拿到这个 JSON 字段
       password string // 小写！就算转成了 JSON，前端也绝对看不见这个字段，因为它被“私有化”了。
   }
   ```
   （这也是为什么你在截图中 User 结构体里的所有字段都是大写的原因，因为你必须让 JSON 解析包能读取它们）。

---

为什么 Go 要这么设计？

在 Java 或 C++ 里，你需要写 public、private、protected 等关键字来控制权限。
Go 语言的设计哲学是“极简”，它不想多造关键字，于是直接用了字母大小写来代替。只要看一眼首字母，你就知道这个东西能不能被外部用。

特殊情况（新手不要用）

Go 语言内部其实内置了一些小写开头的函数，比如 make、len、append、println。这些是编译器级别的内置函数（Built-in），不属于任何包，不要和普通的自定义函数混淆。

总结：
你以后写代码时，如果是给别人用的接口/工具，就大写；如果是自己内部逻辑的零件，就小写。这就是 Go 的规矩！

