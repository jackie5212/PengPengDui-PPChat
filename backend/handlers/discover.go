package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"xq-backend/middleware"
	"xq-backend/models"
)

func DiscoverList(db *sqlx.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := middleware.CurrentUserID(c)

		page := parseIntDefault(c.Query("page"), 1)
		pageSize := parseIntDefault(c.Query("pageSize"), 10)
		if page < 1 {
			page = 1
		}
		if pageSize < 1 {
			pageSize = 10
		}
		offset := (page - 1) * pageSize

		gender := c.Query("gender")
		city := c.Query("city")
		education := c.Query("education")

		ageMin := parseIntDefault(c.Query("ageMin"), 18)
		ageMax := parseIntDefault(c.Query("ageMax"), 60)
		if ageMin < 0 {
			ageMin = 18
		}
		if ageMax <= 0 {
			ageMax = 60
		}
		if ageMin > ageMax {
			ageMin, ageMax = ageMax, ageMin
		}

		clauses := []string{"id <> ?"}
		args := []any{userID}

		if gender != "" {
			clauses = append(clauses, "gender = ?")
			args = append(args, gender)
		}
		if city != "" {
			clauses = append(clauses, "city = ?")
			args = append(args, city)
		}
		if education != "" {
			clauses = append(clauses, "education = ?")
			args = append(args, education)
		}
		// 简易年龄过滤（按 birthday 计算年龄）
		if ageMin > 0 && ageMax > 0 {
			clauses = append(clauses, "birthday IS NOT NULL AND TIMESTAMPDIFF(YEAR, birthday, CURDATE()) BETWEEN ? AND ?")
			args = append(args, ageMin, ageMax)
		}

		where := ""
		for i, cl := range clauses {
			if i == 0 {
				where = "WHERE " + cl
			} else {
				where = where + " AND " + cl
			}
		}

		query := fmt.Sprintf(`
			SELECT id, nickname, avatar, gender, birthday, city, intro, education, salary, marriage
			FROM users
			%s
			ORDER BY created_at DESC
			LIMIT ? OFFSET ?`, where)

		args = append(args, pageSize, offset)

		var list []models.User
		if err := db.Select(&list, query, args...); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"list": list})
	}
}

