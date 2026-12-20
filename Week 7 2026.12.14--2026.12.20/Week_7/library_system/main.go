package main

import (
	"library_system/controller"
	"library_system/database"
	"library_system/repository"
	"library_system/router"
	"library_system/service"
	"log"
)

func main() {
	db, err := database.Init()
	if err != nil {
		panic(err)
	}

	userRepo := repository.NewUserRepository(db)
	bookRepo := repository.NewBookRepository(db)
	borrowRepo := repository.NewBorrowRepository(db)

	authService := service.NewAuthService(userRepo, []byte("secret"))
	bookService := service.NewBookService(bookRepo)
	borrowService := service.NewBorrowService(borrowRepo, bookRepo, db)

	authCtrl := controller.NewAuthController(authService)
	bookCtrl := controller.NewBookController(bookService)
	borrowCtrl := controller.NewBorrowController(borrowService)

	r := router.Setup(router.Deps{
		AuthCtrl:   authCtrl,
		BookCtrl:   bookCtrl,
		BorrowCtrl: borrowCtrl,
	})

	log.Printf("图书馆系统后端服务启动: http://localhost:%s", "8080")
	if err := r.Run(":" + "8080"); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
