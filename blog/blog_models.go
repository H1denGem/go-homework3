package blog

import (
	"time"

	"gorm.io/gorm"
)

type user struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:64;not null"`
	Email     string    `gorm:"size:128;uniqueIndex;not null"`
	Password  string    `gorm:"size:64;not null"`
	PostCount int       `gorm:"default:0"` // 文章数量统计字段
	Posts     []post    `gorm:"foreignKey:UserID"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

type post struct {
	ID            uint      `gorm:"primaryKey"`
	UserID        uint      `gorm:"not null"`
	Title         string    `gorm:"size:128;not null"`
	Content       string    `gorm:"size:1024;not null"`
	CommentCount  int       `gorm:"default:0"`                // 评论数量
	CommentStatus string    `gorm:"size:32;default:'无评论'"` // 评论状态：有评论、无评论
	Comments      []comment `gorm:"foreignKey:PostID"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

type comment struct {
	ID        uint      `gorm:"primaryKey"`
	PostID    uint      `gorm:"not null"`
	Content   string    `gorm:"size:1024;not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

// 题目3：为Post模型添加钩子函数
// AfterCreate钩子：在文章创建时自动更新用户的文章数量统计字段
func (p *post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&user{}).Where("id = ?", p.UserID).UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).Error
}

// 题目3：为Comment模型添加钩子函数
// AfterCreate钩子：在评论创建时更新文章的评论数量和状态
func (c *comment) AfterCreate(tx *gorm.DB) error {
	// 更新文章的评论数量
	if err := tx.Model(&post{}).Where("id = ?", c.PostID).UpdateColumn("comment_count", gorm.Expr("comment_count + ?", 1)).Error; err != nil {
		return err
	}
	// 更新文章的评论状态为"有评论"
	return tx.Model(&post{}).Where("id = ?", c.PostID).Update("comment_status", "有评论").Error
}

// AfterDelete钩子：在评论删除时检查文章的评论数量，如果评论数量为0，则更新文章的评论状态为"无评论"
func (c *comment) AfterDelete(tx *gorm.DB) error {
	// 更新文章的评论数量
	if err := tx.Model(&post{}).Where("id = ?", c.PostID).UpdateColumn("comment_count", gorm.Expr("comment_count - ?", 1)).Error; err != nil {
		return err
	}

	// 检查文章的评论数量是否为0，如果是则更新状态为"无评论"
	var p post
	if err := tx.Model(&post{}).Where("id = ?", c.PostID).First(&p).Error; err != nil {
		return err
	}

	if p.CommentCount == 0 {
		return tx.Model(&post{}).Where("id = ?", c.PostID).Update("comment_status", "无评论").Error
	}

	return nil
}
