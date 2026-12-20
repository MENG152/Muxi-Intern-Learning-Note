使用ER图和UML类图完成学校图书馆系统的设计

使用gin和gorm，MVC架构完成一个图书管理系统的后端服务，包括但不限于：

1. 登陆注册
    
2. 管理员与普通用户权限的差异
    
3. 图书的增删改查，图书信息包括书名，作者，库存(管理员)
    
4. 借书/还书(管理员和普通用户均可)


# 步骤
- 原则：从底层开始写
	先完成：
	Model → UserRepository → JWT → AuthService → Middleware → AuthController → 路由测试

	再完成：
	BookRepository → BookService → BookController

	最后完成：
	BorrowRepository → BorrowService → BorrowController（事务）

1. 获取依赖
	i. gorm
		go get gorm.io/gorm
	ii. mysql
		go get gorm.io/driver/mysql
	iii. bcrypt
		go get golang.org/x/crypto/bcrypt
	iv. jwt
		go get github.com/golang-jwt/jwt/v5
	v. gin
		go get -u github.com/gin-gonic/gin

2. 创建数据库
	docker run -d --name library-system -e MYSQL_ROOT_PASSWORD=123456 -e MYSQL_DATABASE=library -p 3307:3306 -v "D:\meng\华师大\社团\木犀\go_code\Week_7\sql_data" mysql:8.0
3. gorm 连接数据库
	i.建文件夹
	ii.go mod init library-system
	iii.go get gorm.io/gorm 和 go get gorm.io/driver/mysql
	iv.写main.go 测试建表 写models.go
	v.DBeaver 连接MySQL后要在终端里建数据库
4. 初始化管理员账号
	i.用bcrypt加密
		```
		go get golang.org/x/crypto/bcrypt
		```
	ii.写初始化数据库+管理员种子代码
	```go
	//初始化管理员账号,测试使用

    var admin model.User

    err = db.Where("username = ?", "admin").First(&admin).Error

  

    if err == gorm.ErrRecordNotFound {

        hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

        if err != nil {

            panic(err)

        }

        admin = model.User{

            Username:     "admin",

            PasswordHash: string(hash),

            Role:         model.RoleAdmin,

        }

        if err := db.Create(&admin).Error; err != nil {

            panic("创建管理员失败" + err.Error())

        }

        fmt.Println("创建管理员成功")

    } else if err != nil {

        panic(err)

    } else {

        fmt.Println("管理员已存在")

    }
	```
5. 写 JWT生成和解析工具 utils.go
	i.装JWT
		go get github.com/golang-jwt/jwt/v5
6. 写鉴权中间件
7. 写 UserRepository （数据访问层）
8. 写 AuthService （业务层）
9. 写 AuthController + router

# 成果
- ER图
![ER图](./picture/ER图.png)

- UML图
![UML图](./picture/图书馆UML图.png)

- 注册业务跑起来了，感动
![注册业务](./picture/注册业务.png)

