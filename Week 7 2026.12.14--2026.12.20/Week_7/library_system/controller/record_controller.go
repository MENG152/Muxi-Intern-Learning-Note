package controller

import (
	"errors"
	"library_system/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type BorrowController struct {
	borrowService service.BorrowService
}

func NewBorrowController(borrowService service.BorrowService) *BorrowController {
	return &BorrowController{borrowService: borrowService}
}

type borrowRequest struct {
	BookID uint `json:"book_id" binding:"required"`
}

type returnRequest struct {
	BookID uint `json:"book_id" binding:"required"`
}

func (ctrl *BorrowController) Borrow(c *gin.Context) {
	user_ID := userID(c)
	var req borrowRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()})
		return
	}

	if err := ctrl.borrowService.Borrow(user_ID, req.BookID); err != nil {
		respondBorrowError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "借书成功"})
}

func (ctrl *BorrowController) Return(c *gin.Context) {
	user_ID := userID(c)
	var req returnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "参数错误：" + err.Error()})
		return
	}

	if err := ctrl.borrowService.Return(user_ID, req.BookID); err != nil {
		respondBorrowError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "还书成功"})
}

func (ctrl *BorrowController) ListMy(c *gin.Context) {
	user_ID := userID(c)
	records, err := ctrl.borrowService.ListMyRecords(user_ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "查询借阅记录失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": records})
}

// ReturnByPath 支持 /books/:id/return 路径归还，便于按路径调用。
func (ctrl *BorrowController) ReturnByPath(c *gin.Context) {
	user_ID := userID(c)
	id, err := strconv.ParseUint(c.Param("id"), 10, 64) //URL 参数拿到的永远是 string 字符串类型，数据库 ID 是数字 (uint)，所以需要转换
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "图书 ID 无效"})
		return
	}

	if err := ctrl.borrowService.Return(user_ID, uint(id)); err != nil {
		respondBorrowError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "还书成功"})
}

func respondBorrowError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBookNotFound):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrBookUnavailable):
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrAlreadyBorrowed):
		c.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	case errors.Is(err, service.ErrBorrowRecordMissing):
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"message": "服务器错误"})
	}
}

func userID(c *gin.Context) uint {
	user, _ := c.Get("user_id")
	ID, ok := user.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "用户信息错误"})
	}
	return ID
}
