package repositories

import (
	"base-api-golang/utils"
	"math"

	"gorm.io/gorm"
)

func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 10
		}
		offset := (page - 1) * pageSize
		return db.Offset(offset).Limit(pageSize)
	}
}

// Helper untuk menghitung meta pagination
func CalculatePagination(db *gorm.DB, page, pageSize int, model interface{}) utils.Pagination {
	var total int64
	db.Model(model).Count(&total)

	lastPage := int(math.Ceil(float64(total) / float64(pageSize)))

	return utils.Pagination{
		Total:       total,
		CurrentPage: page,
		LastPage:    lastPage,
		PerPage:     pageSize,
	}
}
