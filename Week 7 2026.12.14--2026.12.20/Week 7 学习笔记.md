# MVC 架构：职责划分 + 划分原则

MVC 全称 **Model-View-Controller**，是一种**软件分层架构思想**，目的是把**数据、展示、控制逻辑**拆开，解耦代码。

## 一、三者职责划分

### 1. Model（模型）

> 负责**数据和业务规则**，不关心页面、不关心用户操作。

- 管理数据：数据结构、数据读取/存储（数据库、内存数据）
- 业务逻辑：计算、校验、业务规则
- 状态通知：数据变化时通知视图更新（经典MVC）
- ❌ 不做：界面渲染、接收用户点击事件

> 举例：用户模型，包含姓名、密码；提供方法校验密码、查询用户信息。

### 2. View（视图）

> 负责**展示数据**，只做UI渲染，尽量没有业务逻辑。

- 把Model的数据呈现给用户（页面、界面）
- 接收用户输入/点击，**把事件交给控制器处理**
- ❌ 不做：处理业务、读写数据库、修改数据

> 举例：网页HTML、GUI窗口，只负责展示文字按钮。

### 3. Controller（控制器）

> 是**中间协调者**，连接View和Model。

- 接收View传来的用户请求
- 调用Model执行业务逻辑
- 选择视图，把处理结果交给视图渲染
- ❌ 不做：直接操作UI、写业务核心规则、定义数据结构

> 一句话概括流程（经典MVC）： 用户操作 → View → Controller → 调用Model → Model更新后通知View刷新

> 补充：Web开发常用的MVC（如SpringMVC）是**改良版MVC**，和桌面端经典MVC略有区别：View不再监听Model，由Controller把数据传给View。

## 二、MVC划分原则（核心）

1. **单一职责原则** 每一层只干一类事：Model只管数据业务，View只管展示，Controller只管调度。**一个类不要同时负责UI和业务逻辑**。
2. **关注点分离（Separation of Concerns，SoC）【最核心】** 把“数据是什么、长什么样、怎么响应用户”这三类关注点分开。 好处：改页面不改动业务代码；改业务规则不用动前端界面。
3. **低耦合、高内聚**

- 高内聚：同一模块内部相关逻辑放在一起；
- 低耦合：模块之间依赖尽量少。View尽量不直接依赖Model（Web MVC），通过Controller中转。

4. **模型独立于视图和控制器** Model是最底层，**不依赖View、Controller**。业务逻辑可以复用，同一个Model可以给多个视图使用（例如同一套用户数据，可以给网页视图、小程序视图）。
5. **视图尽量无业务逻辑** 视图只做渲染，不要写复杂判断、计算。复杂逻辑下沉到Model。
6. **控制器只做协调，不写厚重业务** Controller薄，Model厚。控制器不要堆大量业务代码，只负责请求分发、参数转发。

## 三、简单对比记忆

| 组件         | 核心    | 禁止做什么  |
| ---------- | ----- | ------ |
| Model      | 数据+业务 | 界面渲染   |
| View       | 展示UI  | 业务处理   |
| Controller | 调度中转  | 厚重业务逻辑 |

## 四、常见面试简答版

> MVC将程序分为模型、视图、控制器。Model封装数据与业务逻辑；View负责界面展示；Controller接收用户请求，协调Model与View。 划分核心原则是**关注点分离**，辅以单一职责，追求低耦合高内聚，让业务模型独立于界面，便于维护、复用与单元测试。


# go get vs go install

> 一句话总结： **go get：管理当前项目依赖（修改 go.mod，下载源码缓存）；go install：编译源码，把 main 包生成二进制可执行文件安装到 `$GOPATH/bin`，默认不改 go.mod**[Go Package...](https://pkg.go.dev/cmd/go?f_link_type=f_linkinlinenote&flow_extra=eyJkb2NfcG9zaXRpb24iOjAsImRvY19pZCI6ImJmMWYwMjg4ZThiMDFhNjQtMDllZWY0OTQ0MGI4NTJlZCIsImlubGluZV9kaXNwbGF5X3Bvc2l0aW9uIjowfQ%3D%3D)

## 1. go get

✅ 核心职责：**管理模块依赖**

- 把第三方包加入当前项目的 `go.mod`，更新 `require`；下载源码到模块缓存（module cache）
- 作用：**供你代码 import 导入使用的库**（不是装命令行工具）
- 语法示例

```
# 添加/升级项目依赖，写入go.mod
go get gorm.io/gorm
# 指定版本
go get gorm.io/gorm@v1.25.0
# 删除依赖
go get gorm.io/gorm@none
```

- ⚠️ Go1.18+：**go get 不再编译生成二进制**，等价永远带 `-d`（只下载源码，不build）
- 会修改：`go.mod`、`go.sum`
- ❌ 不会：自动把程序编译成可执行文件放到bin目录

## 2. go install

✅ 核心职责：**编译并安装可执行程序（main包）**

- 编译 `main` 包，生成二进制，放到 `$GOPATH/bin`（GOBIN环境变量可改）
- 适合：**安装命令行工具**（gopls、protoc、kind等）
- 语法示例

```
# 全局安装工具，带@版本，**不会修改当前目录go.mod**
go install golang.org/x/tools/gopls@latest
# 编译当前项目内的cmd下程序（使用本项目go.mod里的依赖版本）
go install ./cmd/xxx
```

> 重点：带 `@版本号` 时，**忽略当前目录go.mod**，独立安装这个版本的工具，不会污染你项目依赖。

## 3. 对比表

||go get|go install|
|---|---|---|
|主要用途|给项目添加/更新依赖库|编译main包，安装可执行命令工具|
|是否修改go.mod|✅ 会修改|❌ 带@版本时不修改；不带版本会读取当前go.mod，但**不写入**|
|是否生成二进制|❌ Go1.18后不编译|✅ 编译，输出到GOPATH/bin|
|目标包|普通库包（非main）|main包（带main函数，可执行程序）|
|使用场景|写代码import第三方库|安装全局CLI工具、编译项目内命令|

## 4. 经典易错点（面试常问）

1. 旧版本Go（1.16及更早）`go get` 同时下载+编译安装二进制；**新版本已经拆分，不要用go get装工具**，推荐 `go install xxx@latest`[Go](https://go.dev/doc/go-get-install-deprecation?f_link_type=f_linkinlinenote&flow_extra=eyJpbmxpbmVfZGlzcGxheV9wb3NpdGlvbiI6MCwiZG9jX3Bvc2l0aW9uIjowLCJkb2NfaWQiOiI2YjEyOTdjYTBkYWQwNzExLTE4NGNlZmU1NzY0MzY2MzMifQ%3D%3D)
2. 如果你用 `go get gopls`，会**把gopls写入你项目go.mod**，变成项目依赖，这一般不是你想要的；装工具必须用 `go install`
3. `go install` 只能安装 `main` 包，普通库包无法install

## 5. 面试简答版

> `go get` 用于管理项目依赖，修改go.mod文件，下载第三方库源码，供代码import引用； `go install` 编译main包生成可执行二进制，安装到GOPATH/bin目录，用于安装命令行工具，带版本号时不会修改当前项目go.mod。Go1.18之后go get不再编译程序。


# GORM V2 常用语法

> 安装：`go get gorm.io/gorm`，mysql驱动：`go get gorm.io/driver/mysql` GORM是Go语言的ORM库，结构体映射数据库表，**链式调用**。

## 1. 模型定义（struct + gorm标签）

```
import (
  "gorm.io/gorm"
  "time"
)

type User struct {
  gorm.Model        // 内置字段：ID, CreatedAt, UpdatedAt, DeletedAt（软删除）
  Name string `gorm:"size:32;not null;comment:用户名"`
  Age  int    `gorm:"column:user_age"` // 自定义列名
  Email string `gorm:"uniqueIndex"` // 唯一索引
}
```

标签说明：

- `primaryKey`：主键
- `column:xxx`：指定数据库列名
- `size`：字段长度
- `not null`：非空
- `uniqueIndex`：唯一索引
- `default:xxx`：默认值
- `comment`：注释
- `-"`：忽略该字段，不映射到数据库

连接数据库 & 自动建表

```
dsn := "root:123456@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
if err != nil { panic(err) }

// 自动迁移，创建/更新表结构（不会删除列）
db.AutoMigrate(&User{})
```

## 2. 新增 Create

```
// 单条创建
user := User{Name:"zhangsan", Age:18}
db.Create(&user) // 传入指针，自动回填ID、CreatedAt

// 批量创建
users := []User{{Name:"a"},{Name:"b"}}
db.CreateInBatches(&users, 10) // 每批10条
```

## 3. 查询（最常用，链式Where）

```
var u User
var users []User

// 1. 查第一条，按主键
db.First(&u) // order by id limit1，找不到返回ErrRecordNotFound
db.First(&u, 1) // id=1

// 2. 查所有
db.Find(&users)

// 3. Where条件（推荐占位符写法，防止SQL注入）
db.Where("name = ?", "zhangsan").First(&u)
db.Where("age > ?", 16).Find(&users)

// 多条件 AND
db.Where("name = ? AND age > ?", "zhangsan", 15).Find(&users)

// OR
db.Where("name = ?").Or("age > ?",18).Find(&users)

// 结构体查询：零值会被忽略
db.Where(&User{Name:"zhangsan"}).Find(&users)

// Map查询
db.Where(map[string]any{"name":"zhangsan"}).Find(&users)

// 分页、排序、指定列
db.Select("id,name").Where("age>?",10).Order("age desc").Limit(10).Offset(20).Find(&users)
// Limit条数，Offset偏移量
```

> 重点：`First` 取第一条；`Find` 返回多条；`Take` 随机一条；`Last` 按主键倒序第一条

## 4. 更新 Update / Updates

```
var u User
db.First(&u,1)

// 更新单个字段
db.Model(&u).Update("name", "lisi")

// 更新多个字段，结构体方式：只更新非零值
db.Model(&u).Updates(User{Name:"lisi", Age:20})

// map方式：可以更新零值，推荐
db.Model(&u).Updates(map[string]any{"name":"lisi", "age":0})

// 条件更新（不先查询）
db.Model(&User{}).Where("id=?",1).Update("age",22)
```

⚠️ 坑：不带Model()直接Updates会被当成保存；结构体零值不会更新，想更新0、""要用map

## 4.保存/覆盖更新 Save
坑：Save 会把结构体里所有字段都写回数据库，包括零值（0、空字符串、false）

## 5. 删除 Delete

GORM默认**软删除**（gorm.Model自带DeletedAt），调用Delete只是更新DeletedAt时间，不会真实delete

```
var u User
db.Delete(&u, 1) // 根据主键软删除
db.Where("name=?", "zhangsan").Delete(&User{})

// 物理删除（永久删除）
db.Unscoped().Delete(&u)

// 查询被软删除的数据
db.Unscoped().Where("id=?",1).First(&u)
```

## 6. 事务

```
tx := db.Begin() // 开启事务
if tx.Error != nil {
  // 失败处理
}

// 操作
if err := tx.Create(&user).Error; err != nil {
  tx.Rollback() // 回滚
  return
}

tx.Commit() // 提交事务
```

## 7. 预加载（解决N+1查询问题，关联查询）

以一对多举例，User有多条Order

```
// 一次性查询用户+关联订单，避免N+1
db.Preload("Orders").First(&user,1)
```
### 三种写法

#### 1. 只传 1 个参数（最简单）

```
db.Preload("Book")
```

只预加载 Book 关联，不加任何额外条件。

#### 2. 传 2 个参数：关联名 + 回调函数（就是你代码里用的！）

```
db.Preload("Book", func(db *gorm.DB) *gorm.DB { return db.Unscoped() })
```

第二个参数是回调，用来给关联表写查询条件（Where/Order/Unscoped）。
回调函数：你（主程序）告诉 GORM：等你准备查 Book 图书的时候，**先执行我给你的这一段逻辑（Unscoped），再去查数据库**。这一段逻辑就是回调。

#### 3. 传多个参数：关联名 + SQL 条件 + 占位参数

```
// 预加载状态=已借出的图书
db.Preload("Book", "status = ?", "borrowed")
```

这里：

- 参数 1：`"Book"`
- 参数 2：`"status = ?"`
- 参数 3：`"borrowed"`

> 后面可以继续追加更多占位参数，`args...` 变长，数量没有硬性上限。

## 8. 原生SQL（复杂场景）

```
var name string
db.Raw("select name from users where id = ?",1).Scan(&name)

// 执行原生写SQL
db.Exec("UPDATE users SET age=? WHERE id=?", 20,1)
```

## 9.排序 Order
db.Order("id ASC").Find(&book)  // DESC  传入的是切片

## 关联关系（面试高频）

- **HasMany 一对多**：User 有多个 Order，UserID存于Order
- **BelongsTo 属于**：Order属于User，Order.UserID外键
- **HasOne 一对一**
- **Many2Many 多对多**，需要中间表 `gorm:"many2many:user_roles"`

## 面试简答版

GORM是Go的ORM框架，使用结构体映射数据库表，标签定义字段约束。

- 模型：struct + gorm标签，`gorm.Model`自带创建、更新、软删除字段
- 新增：`Create`、`CreateInBatches`批量插入
- 查询：链式Where，First/Find，`?`占位符防注入，Preload预加载解决N+1
- 更新：`Update`单字段，`Updates`多字段；结构体忽略零值，map支持零值更新
- 删除：默认软删除，Unscoped做物理删除
- 事务：Begin开启，Commit提交，Rollback回滚

## 常见坑（面试常问）

1. Where结构体查询**零值不生效**，要更新0值必须用map
2. 软删除：Delete不是真正删数据，是标记DeletedAt
3. N+1问题：循环内查询关联表，要用Preload预加载
4. First找不到记录会返回`gorm.ErrRecordNotFound`，需要手动判断


# GORM V2 完整可运行示例（MySQL）

> 前置依赖

```
go get gorm.io/gorm
go get gorm.io/driver/mysql
```

完整代码 `main.go`

```
package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

// User 模型，gorm.Model内置 ID, CreatedAt, UpdatedAt, DeletedAt（软删除）
type User struct {
	gorm.Model
	Name  string `gorm:"size:32;not null;comment:用户名"`
	Age   int    `gorm:"comment:年龄"`
	Email string `gorm:"uniqueIndex;size:64"`
}

func main() {
	// 1. DSN 连接串，修改成你自己数据库账号密码库名
	dsn := "root:123456@tcp(127.0.0.1:3306)/gorm_demo?charset=utf8mb4&parseTime=True&loc=Local"

	// 打开数据库连接
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 打印SQL日志，方便调试
	})
	if err != nil {
		panic("数据库连接失败：" + err.Error())
	}

	// 自动迁移：没有表就创建，存在就更新字段，不会删除字段
	err = db.AutoMigrate(&User{})
	if err != nil {
		panic("自动建表失败：" + err.Error())
	}
	fmt.Println("表迁移完成")

	// ========== 2. 创建（新增）==========
	user := User{Name: "张三", Age: 19, Email: "zhangsan@test.com"}
	err = db.Create(&user).Error
	if err != nil {
		fmt.Println("创建失败", err)
	} else {
		fmt.Printf("新增用户成功，id=%d\n", user.ID)
	}

	// 批量创建
	users := []User{
		{Name: "李四", Age: 20, Email: "lisi@test.com"},
		{Name: "王五", Age: 21, Email: "wangwu@test.com"},
	}
	db.CreateInBatches(&users, 2)
	fmt.Println("批量插入完成")

	// ==========3. 查询==========
	var u User
	// 根据主键id查询
	err = db.First(&u, user.ID).Error
	if err != nil {
		fmt.Println("查询失败", err)
	} else {
		fmt.Printf("查询结果：%+v\n", u)
	}

	// where条件查询
	var findUser User
	db.Where("name = ? AND age > ?", "张三", 15).First(&findUser)
	fmt.Printf("条件查询：%+v\n", findUser)

	// 分页查询所有，取前2条，偏移0
	var userList []User
	db.Select("id,name,age").Order("age desc").Limit(2).Offset(0).Find(&userList)
	fmt.Println("分页列表：")
	for _, item := range userList {
		fmt.Printf("\t%+v\n", item)
	}

	// ==========4. 更新==========
	// 方式1：更新单个字段
	db.Model(&findUser).Update("age", 22)

	// 方式2：map更新多字段，可以更新零值
	db.Model(&User{}).Where("id = ?", findUser.ID).Updates(map[string]any{
		"name": "张三改名字",
		"age":  23,
	})

	// ==========5. 删除（默认软删除，只更新DeletedAt）==========
	db.Delete(&User{}, findUser.ID)

	// 查询被软删除的数据需要 Unscoped
	var delUser User
	db.Unscoped().Where("id=?", findUser.ID).First(&delUser)
	fmt.Printf("软删除后的记录：%+v\n", delUser)

	// 物理删除，永久删除这条数据
	db.Unscoped().Delete(&User{}, findUser.ID)

	// ==========6. 事务示例 ==========
	tx := db.Begin()
	if tx.Error != nil {
		panic(tx.Error)
	}

	u1 := User{Name: "事务用户A", Age: 18, Email: "a@test.com"}
	if err = tx.Create(&u1).Error; err != nil {
		tx.Rollback() // 出错回滚
		fmt.Println("事务失败，回滚")
		return
	}
	// 模拟报错，打开下面一行测试回滚效果
	// err = errors.New("模拟异常")
	if err != nil {
		tx.Rollback()
		return
	}
	tx.Commit()
	fmt.Println("事务提交成功")
}
```

## 运行前准备

1. 在MySQL提前创建数据库 `gorm_demo`

```
CREATE DATABASE gorm_demo CHARACTER SET utf8mb4;
```

2. 修改代码中DSN里面的账号密码，改成你本地MySQL的账号密码
3. 执行：`go run main.go`

## 关键点说明

1. `db.Create(&user)` 必须传**结构体指针**，GORM自动回填ID、CreatedAt
2. `First` 查单条，找不到返回 `gorm.ErrRecordNotFound`；`Find` 查询多条，放切片
3. `?` 占位符，防止SQL注入，**不要拼接字符串写SQL**
4. 默认软删除，Delete不会执行DELETE语句，而是UPDATE设置deleted_at
5. 事务：Begin开启，Commit提交；任何异常Rollback回滚

## 拓展：一对多关联简单示例（追加）

```
// 用户有多个订单
type Order struct {
	gorm.Model
	UserId uint
	Title  string
}
type UserHasOrder struct {
	gorm.Model
	Name   string
	Orders []Order //一对多
}

// 查询用户并预加载订单，解决N+1
var uo UserHasOrder
db.Preload("Orders").First(&uo, 1)
```
# gorm.Model
```go
type Model struct{
	ID          uint             `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt   `gorm:"index"`
}
```
软删除

# GORM V2 预制 error 变量（`gorm.io/gorm`包）

> 导入：`import "gorm.io/gorm"` ✅ 判断错误**必须用 `errors.Is()`**，不要直接 `==`（Go 1.13+ 错误包装机制）

## 🔥 业务最常用（写Auth/User业务一定会碰到）

1. **`gorm.ErrRecordNotFound`** 查询 `First / Last / Take`，没找到这条记录时返回。

> ⚠️ 注意：`Find`返回空切片**不会**报这个错！只有期望拿到单条记录的方法才会触发。

```
user := model.User{}
err := db.First(&user, 999).Error
if errors.Is(err, gorm.ErrRecordNotFound) {
    // 用户不存在
}
```

2. **`gorm.ErrDuplicatedKey`** 唯一键冲突（MySQL 1062），注册用户名重复场景！正好适配你的Auth注册。

> 需要开启 `TranslateError: true` 才会把原生数据库错误翻译成这个gorm错误（gorm配置项）

```
res := db.Create(&user)
if errors.Is(res.Error, gorm.ErrDuplicatedKey) {
    // 用户名重复
}
```

3. **`gorm.ErrForeignKeyViolated`** 外键约束违反（比如插入的外键id在主表不存在），同样依赖`TranslateError`。

## 📌 其余内置预定义Error

```
var (
	ErrInvalidTransaction = errors.New("invalid transaction")        // 非法事务，commit/rollback错误
	ErrNotImplemented = errors.New("not implemented")                // 功能未实现
	ErrMissingWhereClause = errors.New("WHERE conditions required")  // 缺少where，阻止全表更新/删除（BlockGlobalUpdate）
	ErrUnsupportedRelation = errors.New("unsupported relations")     // 不支持的关联关系
	ErrPrimaryKeyRequired = errors.New("primary key required")       // 需要主键
	ErrModelValueRequired = errors.New("model value required")
	ErrModelAccessibleFieldsRequired = errors.New("model accessible fields required")
	ErrSubQueryRequired = errors.New("sub query required")
	ErrInvalidData = errors.New("unsupported data")
	ErrUnsupportedDriver = errors.New("unsupported driver")
	ErrRegistered = errors.New("registered")
	ErrInvalidField = errors.New("invalid field")
	ErrEmptySlice = errors.New("empty slice found")
	ErrDryRunModeUnsupported = errors.New("dry run mode unsupported")
	ErrInvalidDB = errors.New("invalid db")
	ErrInvalidValue = errors.New("invalid value, should be pointer to struct or slice")
	ErrInvalidValueOfLength = errors.New("invalid association values, length doesn't match")
	ErrPreloadNotAllowed = errors.New("preload is not allowed when count is used")
)
```

## 配置 TranslateError（重点！ErrDuplicatedKey / ErrForeignKeyViolated 依赖它）

默认情况下，数据库原生错误不会自动转为`gorm.ErrDuplicatedKey`，需要在打开DB的时候开启翻译：

```
db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
    TranslateError: true, // 开启：数据库错误翻译成gorm预制error
})
```

## 结合你AuthService注册的实战示例

```
func (a *authService) Register(username, password, role string) (*model.User, error) {
	hashPwd, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Username: username,
		Password: string(hashPwd),
		Role: role,
	}
	err = a.repo.Create(user)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return nil, errors.New("用户名已存在")
	}
	return user, err
}
```

## 面试高频考点

1. `ErrRecordNotFound` 只用在 `First/Last/Take`；Find查询空结果不返回这个错误。
2. 判断错误**不能用 `err == gorm.ErrRecordNotFound`**，要用 `errors.Is`（因为gorm会wrap错误）。
3. `ErrDuplicatedKey`、`ErrForeignKeyViolated` 需要开启`TranslateError`才生效。
4. `ErrMissingWhereClause`：GORM默认禁止不带WHERE的Update/Delete，防止误删全表。

----

在 GORM 里，几乎所有的数据库操作都会返回一个 *gorm.DB 对象，而错误信息就放在它的 .Error 字段里。

判断什么时候写 .Error，核心看这一步是不是真正去执行 SQL 了：

1. 需要写 .Error 的：最终执行 SQL 的方法

这些是“终结方法”，执行完会真正访问数据库，要在最后取 .Error 判断成败：

· 新增：Create、Save
· 查询：First、Find、Take、Last、Count、Scan、Pluck
· 更新：Update、Updates、UpdateColumn
· 删除：Delete
· 原生/执行：Exec、Raw

写法：

```go
return r.db.Create(book).Error
return r.db.First(&book, id).Error
return r.db.Where("user_id = ?", uid).Find(&records).Error
return r.db.Delete(&model.Book{}, id).Error
```

2. 不用写 .Error 的：中间组装条件的方法

这些只是把查询条件拼起来，还没真正查库，返回的还是 *gorm.DB，通常不用取 .Error：

· Model、Where、Order、Limit、Offset
· Select、Omit、Preload、Joins
· Group、Having、Table、Debug

写法：

```go
// 前面都是拼条件，不用 .Error
err := r.db.Model(&model.Book{}).
    Where("id = ?", id).
    Update("stock", 10).Error // 最后真正执行时才取 .Error
```

如果中间每一行都写 .Error 反而很啰嗦，也没意义。

3. 几个特殊情况

· AutoMigrate：它直接返回 error，不是 *gorm.DB，所以不能写 .Error：
  ```go
  err := db.AutoMigrate(&model.User{}, &model.Book{})
  ```
  不检查错误也可以直接 db.AutoMigrate(...)，但建议判断 err。
· Find 查不到数据：.Error 通常是 nil，只是结果切片为空，不算错误。
· First 查不到数据：.Error 会是 gorm.ErrRecordNotFound，需要区分处理：
  ```go
  err := db.First(&book, id).Error
  if errors.Is(err, gorm.ErrRecordNotFound) {
      // 图书不存在
  }
  ```

4. 一句话规律

链式条件不取 .Error，最后一步执行 SQL 的方法统一取 .Error 并返回或处理。
比如 Repository 里最常见的写法就是：

```go
return r.db.Where(...).First(&book).Error
```

# Errors 包
1. `errors.New(text string) error` ✅【最常用】

创建一个简单错误，传入字符串，返回 error 接口。

```
return errors.New("非法签名方法")
return errors.New("登录状态无效")
```

就是你 ParseToken 代码里在用的！

2. `errors.Is(err, target error) bool` ✅【判断 gorm 错误必用】

**递归解包 error 链，判断 err 里面是否包含 target 错误**

> 不要直接 `err == gorm.ErrRecordNotFound`，有包装的时候会失效，必须用`errors.Is`

```
if errors.Is(err, gorm.ErrDuplicatedKey) {
    //用户名重复
}
```

原理：一层层`Unwrap`，在错误链里查找目标错误。

# ER图

![[Pasted image 20261218201653.png]]

- 矩形：表示实体
- 椭圆形：表示字段
- 主键：在字段上使用下划线
- 菱形：外键约束



# UML 类图（Unified Modeling Language 类图）

> 一句话定位：**UML类图是静态结构图，用来描述系统里的类、类的属性、方法，以及类和类之间的关系**，做设计、写后端（Go/Java）、数据库建模、MVC架构设计都常用。

## 1. 类的表示（矩形框，分3层）

```
+---------------------------+
|        类名（ClassName）    |  第1层：类名
+---------------------------+
| - name: string            |  第2层：属性（成员变量）
| # age: int                |
| + id: uint                |
+---------------------------+
| + GetName() string        |  第3层：方法（成员函数）
| - setAge(age int)         |
+---------------------------+
```

### 访问修饰符

- `+` public：公开，外部可以访问
- `-` private：私有，仅本类内部
- `#` protected：受保护，本类+子类
- ~ 表示包属性或操作

> 简写：画草图的时候可以省略属性/方法，只写类名。

---

## 2. 类之间 6 种关系

> 强弱顺序：**泛化 > 实现 > 组合 > 聚合 > 关联 > 依赖**

### ① 泛化（Generalization）——继承

✅ 含义：**is-a**，是一种。子类继承父类。 ✅ 图形：**空心三角实线**，三角指向父类 例：`Dog` 继承 `Animal`，狗是动物

```
Animal
   △
   |
Dog
```

- 子类获得父类的属性和方法，同时可以增加自己的属性和方法，并重写父类方法实现更具体的行为

### ② 实现（Realization）——接口实现

✅ 含义：类实现接口。类满足接口定义的契约。can-do / 具备某种能力 ✅ 图形：**空心三角虚线**，三角指向接口 例：`Student` 实现 `Person` 接口

```
<<interface>> Person
      △
     - - -
Student
```

> `<<interface>>` 标记代表这是接口

### ③ 组合（Composition）——强包含（整体-部分，同生共死）

✅ 含义：整体包含部分；**整体销毁，部分一起销毁**。 ✅ 图形：**实心菱形实线**，菱形在整体这边 例子：`计算机` 包含 `CPU`；电脑报废，CPU跟着一起销毁。

```
Computer ◆—————— CPU
```

- 在代码里表现为整体自己负责创建、持有部分，并不把部分暴露出去分享。闭包实现形式
- 整体和部分的生命周期是一样的

### ④ 聚合（Aggregation）——弱包含（整体-部分，可独立存活）

✅ 含义：整体包含部分；**整体销毁，部分可以单独存在**。has-a ✅ 图形：**空心菱形实线**，菱形在整体这边 例子：班级包含学生；班级解散，学生依然存在。

```
Class ◇—————— Student
```
- 整体包含部分，但部分可以脱离整体独立存在，两者的生命周期不同

> 区分记忆：
> 
> - 组合：实心菱形，同生共死（强）
> - 聚合：空心菱形，可独立（弱）

### ⑤ 关联（Association）——普通关联，互相知道对方

✅ 含义：类之间有联系，可以双向。 has-a / knows-a ✅ 图形：**实线**，可以标注多重度（一对多，多对多） 例子：用户和订单，**1个User有多个Order**

```
User ─────────── Order
 1                *
```

多重度含义：

- `1`：一个
- `*`：0个或多个
- `0..1`：0或1个
- `1..*`：至少1个

- 关联表示两个类之间存在长期的、结构性的“有联系/拥有/知道/对应”关系；在代码里通常是一个类持有另一个类的字段或集合，在数据库里通常对应外键或关联表

### ⑥ 依赖（Dependency）——临时使用，最弱关系

✅ 含义：一个类**临时用到另一个类**（方法参数、局部变量），用完就没。不是成员变量。uses-a ✅ 图形：**虚线箭头**，箭头指向被依赖的类 例子：`Service` 的方法接收 `DB` 作为参数，临时使用DB。

```
Service ------> DB
```

- 单向性：通常是A依赖B，A知道/使用B，但B不知道A

---

## 3. 快速区分口诀

1. 空心三角实线：继承（泛化 is-a）
2. 空心三角虚线：实现接口
3. 实心菱形实线：组合（同生共死）
4. 空心菱形实线：聚合（整体部分，各自独立）
5. 普通实线：关联（成员变量持有对方）
6. 虚线箭头：依赖（方法参数临时用）


# Gin初步使用

## 第一步：安装 Gin 并初始化项目

首先创建一个新的项目文件夹并初始化 Go 模块：

终端窗口

```
mkdir gin-quickstart && cd gin-quickstartgo mod init gin-quickstart
```

添加 Gin 作为依赖：

终端窗口

```
go get -u github.com/gin-gonic/gin
```

---

## 第二步：创建你的第一个 Gin 应用

创建一个名为 `main.go` 的文件：

终端窗口

```
touch main.go
```

打开 `main.go` 并添加以下代码：

```
package main
import "github.com/gin-gonic/gin"
func main() {  router := gin.Default()  router.GET("/ping", func(c *gin.Context) {    c.JSON(200, gin.H{      "message": "pong",    })  })  router.Run() // listens on 0.0.0.0:8080 by default}
```

# Gin 常用函数/方法（结合你当前JWT鉴权项目，挑最常用）

> 导入包：`import "github.com/gin-gonic/gin"` Gin 分成三大块：**Engine 引擎函数、RouterGroup路由分组、Context上下文方法（用的最多！鉴权、拿参数、返回响应全靠它）**

## 一、Engine 引擎（r := gin.Default()）

```
// 创建引擎
gin.Default()   // 自带Logger日志 + Recovery崩溃恢复中间件（写项目首选）
gin.New()       // 裸引擎，没有默认中间件，需要自己加

// 运行服务
r.Run(":8080")  // 启动http服务，监听端口，底层封装http.ListenAndServe

// 全局中间件
r.Use(middleware) // 全局注册中间件，所有请求都会经过

// 路由注册
r.GET(path, handler)
r.POST(path, handler)
r.PUT(path, handler)
r.PATCH(path, handler)
r.DELETE(path, handler)
r.Any(path, handler) // 匹配任意HTTP方法

r.NoRoute(handler) // 404兜底处理

// 路由分组
apiGroup := r.Group("/api") // 创建路由组，可以挂载分组中间件
apiGroup.Use(AuthMiddleware()) // 分组中间件（就是你鉴权中间件放这里！）

// 运行模式
gin.SetMode(gin.DebugMode)    //开发
gin.SetMode(gin.ReleaseMode)  //生产，关闭debug日志
gin.SetMode(gin.TestMode)     //单元测试
```

## 二、Context *gin.Context（c *gin.Context，**鉴权中间件核心**）

> 一次请求就生成一个Context，中间件、handler共用，用完回收。
> c 贯穿这次请求全过程的上下文对象，负责读请求、写响应、传临时数据、控制流程

### ✅ 1. 中间件控制函数（你写Auth鉴权中间件必用）

```
c.Next()    // 放行：执行后面的中间件/业务handler
c.Abort()   // 终止后续流程，不再往下走（校验token失败时用！）
c.AbortWithStatus(401) // 终止并设置状态码，不返回body
c.AbortWithStatusJSON(401, gin.H{"msg":"请登录"}) //终止+返回json（鉴权失败最常用）
```

### ✅ 2. 存/取请求内临时数据（你存登录用户用！）

```
c.Set("user", user) // 存，中间件里把user存入上下文
val, exists := c.Get("user") // 取，业务handler拿到登录用户
// 还有 GetBool/GetInt/GetString 快速获取指定类型
```

### ✅3. 获取请求参数

```
// ① url路径参数 /user/:id
id := c.Param("id")

// ② url查询参数 ?name=xxx
name := c.Query("name")
name := c.DefaultQuery("name","guest") //无参数给默认值
name,ok := c.GetQuery("name") // 判断参数是否存在

// ③ post表单 / json参数
c.ShouldBindJSON(&req) // 【高频】把请求json绑定到结构体，带校验（推荐）
c.ShouldBind(&req)
c.PostForm("key") // 获取form表单字段
```

### ✅4. 返回响应（返回数据给前端）

```
c.JSON(200, gin.H{"code":0,"data":user}) //返回json，gin.H本质是map[string]any
c.String(200,"hello")
c.HTML(200,"index.html",data) // 服务端渲染页面
c.Redirect(302,"/login") // 页面重定向（跳转登录页）
```

### ✅5. 请求头、Cookie（拿Token就从Header拿！）

```
tokenStr := c.GetHeader("Authorization") // 获取请求头，拿JWT！
cookieVal,err := c.Cookie("session_id")
```

## 三、gin.H 是什么

`gin.H` 只是一个类型别名：`type H map[string]any`

```
gin.H{
    "code":200,
    "msg":"ok",
    "data":user,
}
```

# 🎯 和你鉴权中间件配套示例（直接看懂）

```
func AuthMiddleware(authSvc service.AuthService) gin.HandlerFunc{
    return func(c *gin.Context) {
        //1. 获取header里面token
        tokenStr := c.GetHeader("Authorization")
        user,err := authSvc.ParseToken(tokenStr)
        if err != nil {
            // 校验失败，终止请求，返回401
            c.AbortWithStatusJSON(401,gin.H{"msg":"登录失效，请登录"})
            return
        }
        // token合法，存入上下文，交给后面业务接口
        c.Set("user",user)
        c.Next() //放行
    }
}
```

# 面试精简重点

1. `c.Next()`：**先执行后面handler，handler跑完再回到Next后面代码**（可以做后置处理）
2. `c.Abort()`：只是停止**后续中间件/handler**，不会直接return函数，记得手动return
3. `ShouldBindJSON`：参数绑定，自动校验结构体tag（binding:"required"）
4. 路由分组`.Use()` 给一组接口统一挂载鉴权中间件，登录注册接口**不加入这个分组**，避免死锁。

## 补充区分

- `ShouldBindXXX`：校验失败不会把错误写进响应，自己处理错误（业务推荐）
- `BindXXX`：校验失败会直接返回400，中断请求

# JWT（JSON Web Token）整体结构

JWT字符串格式：`Header.Payload.Signature`，**三段用 `.` 分隔**，前两段是Base64URL编码（只是编码，不是加密，可以直接解码看到内容，**不能放密码、手机号这类敏感数据**）

## 1. Header 头部（第一段）

作用：记录元信息，告诉后端**用什么签名算法**

```
{
  "alg": "HS256", // 签名算法：HS256(HMAC对称) / RS256(RSA非对称)
  "typ": "JWT"    // 令牌类型，固定JWT
}
```

## 2. Payload 载荷（第二段，Claims声明）

存放要传递的数据，分**注册声明（标准预定义）** + **自定义声明**

> 注册声明（推荐使用，面试常考）

- `iss` Issuer：签发者（谁发的token）
- `exp` Expiration Time：过期时间戳（最重要！到时间失效）
- `sub` Subject：主题，一般放用户id
- `iat` Issued At：签发时间（什么时候生成）
- `aud` Audience：受众，给谁用
- `nbf` Not Before：在此时间前token无效

> 自定义声明：自己业务数据，比如用户名、角色

```
{
  "sub": "10001",
  "name": "张三",
  "role": "admin",
  "iat": 1734500000,
  "exp": 1734586400
}
```

## 3. Signature 签名（第三段，核心安全部分）

计算公式（HS256对称算法）：

```
Signature = HMAC-SHA256(
  base64url(Header) + "." + base64url(Payload),
  secret密钥
)
```

✅ 作用：校验**Header和Payload有没有被篡改**。 如果有人修改payload里面的userid，重新算签名和原始签名对不上，直接拒绝。

> 密钥只有服务端持有，前端拿不到。

---

# Go jwt/v5包（`github.com/golang-jwt/jwt/v5`）里面核心内容

### 核心结构体

1. `Token`：代表整个JWT对象
    - `Header` 头部map
    - `Claims` 载荷声明
    - `Signature` 签名
2. `RegisteredClaims`：内置标准注册声明结构体（iss/exp/sub/iat等），实现了Claims接口

> 我们一般自定义结构体**嵌入 RegisteredClaims**，来增加自定义字段

### 核心函数

- `jwt.NewWithClaims()`：创建token对象
- `token.SignedString(secret)`：传入密钥，生成最终JWT字符串
- `jwt.ParseWithClaims()`：解析token字符串，校验签名、过期时间，拿到claims
- `SigningMethodHMAC / SigningMethodRSA`：各类签名算法实现

## Go最简示例（衔接你前面Go学习）

```
package main

import (
	"fmt"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

// 自定义Claims，嵌入标准注册声明
type MyClaims struct {
	UserId uint   `json:"user_id"`
	Name   string `json:"name"`
	jwt.RegisteredClaims
}

func main() {
	secret := []byte("my-secret-key-123") // 密钥，生产环境放配置，不要硬编码

	// 构建载荷
	claims := MyClaims{
		UserId: 1,
		Name: "张三",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)), //2小时过期
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "my-server",
		},
	}

	// 创建token，指定HS256算法
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// 签名得到完整jwt字符串
	tokenStr, _ := token.SignedString(secret)
	fmt.Println("JWT：", tokenStr)

	// ========== 解析校验token ==========
	parseToken, err := jwt.ParseWithClaims(tokenStr, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err == nil && parseToken.Valid {
		c, ok := parseToken.Claims.(*MyClaims)
		if ok {
			fmt.Println("解析成功，用户id：", c.UserId)
		}
	}
}
```

# 重要坑点

1. Payload只是Base64编码，**不是加密**，敏感信息不能存入！
2. JWT一旦签发，**在过期前无法主动失效**（无状态）；想要主动下线，要Redis黑名单
3. 密钥一定要保管好，HS256泄露后攻击者可以伪造任意token
4. 时间是Unix时间戳（秒）

----

github.com/golang-jwt/jwt/v5 这个包的核心内容可以围绕 “载荷（Claims）”、“签名方法”、“生成与解析” 以及 “错误与选项” 来理解。你后续写登录和中间件时，主要就是和下面这些类型和函数打交道。

📦 Claims：Token 里装什么

Claims 是 JWT 的核心，用来承载用户信息。v5 版本中，Claims 是一个接口，最常用的实现有两种：

· RegisteredClaims：JWT 标准预定义的字段集合，推荐在自己的结构体中嵌入它，并额外添加业务字段（如 UserID、Role）。它包含了 exp（过期时间）、iat（签发时间）、iss（签发者）、sub（主题）、aud（受众）、nbf（生效时间）等标准字段。
· MapClaims：一个 map[string]interface{} 类型，使用上更灵活，但会失去编译期的类型检查。

✍️ 签名方法：用什么算法签

· SigningMethod 接口：所有签名算法的通用接口。
· SigningMethodHMAC 结构体：实现了 HMAC-SHA 系列算法。通常使用预定义的 jwt.SigningMethodHS256 实例，它要求密钥类型为 []byte。

🔐 生成与解析：核心操作

· 生成 Token：
  · jwt.NewWithClaims(method, claims)：创建一个新的 *jwt.Token 实例。
  · (*Token).SignedString(key)：使用给定的密钥对 Token 进行签名，返回最终的字符串。
· 解析 Token：
  · jwt.ParseWithClaims(tokenString, claims, keyFunc, ...)：最常用的解析函数。它会验证签名，并将解析出的内容填充到 claims 中。
  · keyFunc (Keyfunc)：一个回调函数，用于返回验证签名所需的密钥。在回调中可以校验签名算法是否符合预期。
· 解析选项（ParserOption）：用于强化解析安全性。例如，使用 jwt.WithValidMethods([]string{"HS256"}) 来强制限定算法，或使用 jwt.WithExpirationRequired() 强制要求 Token 必须包含过期时间。

⚠️ 错误处理：预定义错误

· jwt.ErrTokenExpired：Token 已过期的错误。在中间件中可以通过 errors.Is(err, jwt.ErrTokenExpired) 来区分“过期”和“无效”。
· jwt.ErrTokenSignatureInvalid：签名无效的错误。

你接下来写登录接口时，核心就是构造一个嵌入了 RegisteredClaims 的自定义结构体，然后用 jwt.NewWithClaims 和 SignedString 生成 Token；写中间件时则用 jwt.ParseWithClaims 来解析和校验。


# 接口
1. 不是「分层就必须每层都写接口」，**接口不是分层的标配，是解决「多实现替换」的工具**
2. Repository 写接口，目的是隔离数据库这个外部依赖；
3. Service 是业务逻辑载体，业务本身很少替换，所以一般直接结构体；结构体的作用：**收纳这个业务模块需要的全部依赖，给业务方法提供接收者`(s *UserService)`**
4. Controller 一般也直接结构体（或者 http handler 函数，连结构体都不用）


# `golang.org/x/crypto/bcrypt`包内容

> 作用：**单向密码哈希，专门用来存用户密码**，不可逆，自带随机 salt，算法故意设计得很慢，防止暴力破解。 安装：`go get golang.org/x/crypto/bcrypt`

## 一、核心两个函数（99% 场景只用这两个）

### 1. `GenerateFromPassword(password []byte, cost int) ([]byte, error)`

> 注册的时候调用：明文密码 → 生成 bcrypt 哈希

- 参数
    - `password []byte`：明文密码字节切片
    - `cost`：开销系数，越大越慢，算力越高。cost+1，计算量翻倍（2^cost 轮运算）
- 返回：**完整 hash 字节**，里面**自带版本、cost、随机 salt**，直接存入数据库，**不用单独存 salt 字段**

> ⚠️限制：bcrypt 原生最多只处理 72 字节密码，超过直接报错

```
hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
```

### 2. `CompareHashAndPassword(hashedPassword, password []byte) error`

> 登录的时候调用：对比数据库里存的 hash 和 用户输入的明文密码

- 参数：第一个是数据库取出的 hash，第二个是用户提交的明文密码
- 返回：匹配返回`nil`；不匹配返回错误。

> 底层用`crypto/subtle`恒定时间对比，**防止计时攻击**

```
// 校验密码
err := bcrypt.CompareHashAndPassword(hash, []byte("123456"))
if err == nil {
    //密码正确
}
```

## 二、内置常量

```
const (
	MinCost     int = 4   // 最小cost
	MaxCost     int = 31  // 最大cost
	DefaultCost int = 10  // 默认开销，推荐直接使用
)
```

## 三、内置错误变量 & 错误类型

### 预定义 error 变量

`var ErrHashTooShort = errors.New("crypto/bcrypt: hashedSecret too short to be a bcrypted password")`

> hash 字符串长度不足，不是合法 bcrypt 哈希

### 自定义 error 类型（可以类型断言判断错误种类）

1. `HashVersionTooNewError`：bcrypt 版本号太高，当前包无法解析
2. `InvalidCostError`：hash 里解析出来的 cost 非法
3. `InvalidHashPrefixError`：bcrypt 哈希必须以`$2a$ / $2b$`开头，前缀不对就报这个

> 一般业务里，不用精细区分；只要`CompareHashAndPassword`返回 err，统一判定密码错误即可。


# log 包
Go 标准库的 log 包主要用来输出运行日志。它比 fmt.Println 多做了三件事：自动加时间戳、可加前缀、可设置输出位置。

你之前在 main.go 里写的 log.Printf、log.Fatalf 就是来自这个包。

1. 最常用的打印函数

分三组，每组三个（普通、Printf 格式化、Println 换行）：

普通打印（不会退出程序）

```go
log.Print("普通日志")
log.Printf("服务端口: %s", "8080")
log.Println("带换行")
```

致命打印（打印后直接退出程序）

```go
log.Fatal("致命错误")
log.Fatalf("服务启动失败: %v", err)
log.Fatalln("挂了")
```

Fatal 打印完会调用 os.Exit(1)，后面的代码不会执行。你代码里启动服务失败时用的就是 log.Fatalf。

恐慌打印（打印后 panic）

```go
log.Panic("触发 panic")
log.Panicf("panic: %v", err)
```

打印后直接触发 panic，可以被 recover 捕获。

2. 默认行为

默认输出到标准错误（stderr），格式自带日期和时间：

```text
2026/12/20 00:31:06 图书馆系统后端服务启动: http://localhost:3307
```

默认 flag 是 LstdFlags，即 Ldate | Ltime。

3. 修改格式和输出位置

```go
// 显示日期、时间、具体文件名和行号
log.SetFlags(log.LstdFlags | log.Lshortfile)

// 加统一前缀
log.SetPrefix("[library] ")

// 把日志写到文件，而不是控制台
f, _ := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
log.SetOutput(f)
```

常用 flag：

· log.Ldate：日期 2026/12/20
· log.Ltime：时间 00:31:06
· log.Lmicroseconds：微秒
· log.Lshortfile：文件名:行号（如 main.go:39）
· log.Llongfile：完整路径:行号
· log.LstdFlags：默认的日期+时间

4. 自定义 Logger

如果不想影响全局日志，可以创建自己的实例：

```go
logger := log.New(os.Stdout, "[APP] ", log.LstdFlags|log.Lshortfile)
logger.Println("自定义日志")
```

底层类型就是 *log.Logger。

5. 结合你的项目

· 启动提示：log.Printf("图书馆系统后端服务启动: http://localhost:%s", port)
· 启动失败：log.Fatalf("服务启动失败: %v", err)
· 平时排查问题也可以打：log.Printf("用户 %s 借书 %d 失败: %v", username, bookID, err)
· Gin 默认的 [GIN] 请求日志是 Gin 自己的 logger，和标准库 log 是分开的。

6. 小提醒

· log.Fatal 会立刻退出，不会执行后面的 defer，适合 main 启动阶段；业务请求里不要用，否则一个请求出错整个服务就挂了。
· 业务错误应该返回 error 给 Controller 处理，不要直接 log.Fatal。
· 正式项目常用第三方结构化日志（如 zap、logrus，Go 1.21+ 还有标准库 log/slog），但作业里标准 log 完全够用。

