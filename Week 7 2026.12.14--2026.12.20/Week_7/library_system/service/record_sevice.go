package service

import (
	"errors"
	"library_system/model"
	"library_system/repository"
	"time"

	"gorm.io/gorm"
)

var (
	ErrBookUnavailable     = errors.New("图书库存不足")
	ErrAlreadyBorrowed     = errors.New("你已借阅该书且尚未归还")
	ErrBorrowRecordMissing = errors.New("未找到可归还的借阅记录")
)

type BorrowService interface {
	Borrow(userID, bookID uint) error
	Return(userID, bookID uint) error
	ListMyRecords(userID uint) ([]model.BorrowRecord, error)
}

type borrowService struct {
	borrowRepo repository.RecordRepository
	bookRepo   repository.BookRepository
	db         *gorm.DB
}

func NewBorrowService(borrowRepo repository.RecordRepository, bookRepo repository.BookRepository, db *gorm.DB) BorrowService {
	return &borrowService{borrowRepo: borrowRepo, bookRepo: bookRepo, db: db}
}

func (s *borrowService) Borrow(userID, bookID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error { //使用 GORM 闭包事务：保证「修改借阅记录」和「修改图书库存」这两个数据库操作，同时成功或者同时失败，不会出现数据不一致
		book, err := s.bookRepo.FindByID(bookID) //回调函数能自动管理事务，不用手动管理
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBookNotFound
			}
			return err
		}

		if book.Stock <= 0 {
			return ErrBookUnavailable
		}

		active, err := s.borrowRepo.FindActiveByUserAndBook(userID, bookID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if active != nil {
			return ErrAlreadyBorrowed
		}

		//修改图书库存
		book.Stock--
		if err := s.bookRepo.Update(book); err != nil {
			return err
		}

		record := &model.BorrowRecord{
			UserID:   userID,
			BookID:   bookID,
			Status:   model.StatusBorrowed,
			BorrowAt: time.Now(),
		}
		return s.borrowRepo.Create(record)
	})
}

func (s *borrowService) Return(userID, bookID uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		record, err := s.borrowRepo.FindActiveByUserAndBook(userID, bookID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrBorrowRecordMissing
			}
			return err
		}

		now := time.Now()
		record.Status = model.StatusReturned
		record.ReturnAt = &now
		if err := s.borrowRepo.Update(record); err != nil {
			return err
		}

		book, err := s.bookRepo.FindByID(bookID)
		if err != nil {
			// 图书已被删除时只更新借阅记录，不再回补库存。
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}

		book.Stock++
		return s.bookRepo.Update(book)
	})
}

func (s *borrowService) ListMyRecords(userID uint) ([]model.BorrowRecord, error) {
	return s.borrowRepo.ListByUser(userID)
}
