package blog

import (
	"homework03/testutil"
	"testing"

	"gorm.io/gorm"
)

func TestModelSetup(t *testing.T) {
	db := testutil.NewTestDB(t, "blog.db")

	if err := db.AutoMigrate(&user{}, &post{}, &comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 填充测试数据
	seedTestData(t, db)
}

// seedTestData 填充测试数据到数据库
func seedTestData(t *testing.T, db *gorm.DB) {
	t.Helper()

	// Clean up existing data
	db.Exec("PRAGMA foreign_keys = OFF")
	db.Exec("DELETE FROM comments")
	db.Exec("DELETE FROM posts")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM sqlite_sequence WHERE name IN ('comments', 'posts', 'users')")
	db.Exec("PRAGMA foreign_keys = ON")

	// 创建测试用户
	users := []user{
		{Name: "张三", Email: "zhangsan@example.com", Password: "hashed_password1"},
		{Name: "李四", Email: "lisi@example.com", Password: "hashed_password2"},
		{Name: "王五", Email: "wangwu@example.com", Password: "hashed_password3"},
	}

	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Logf("创建用户失败: %v", err)
		}
	}

	// 创建测试文章
	posts := []post{
		{UserID: 1, Title: "Go语言入门", Content: "Go是一门简洁的编程语言"},
		{UserID: 1, Title: "GORM进阶技巧", Content: "学习GORM的高级特性"},
		{UserID: 2, Title: "数据库设计原则", Content: "如何设计高效的数据库模式"},
		{UserID: 2, Title: "微服务架构实践", Content: "构建可扩展的微服务系统"},
		{UserID: 3, Title: "算法与数据结构", Content: "计算机科学的基础"},
		{UserID: 3, Title: "Web开发最佳实践", Content: "构建现代Web应用的指南"},
	}

	for i := range posts {
		if err := db.Create(&posts[i]).Error; err != nil {
			t.Logf("创建文章失败: %v", err)
		}
	}

	// 创建测试评论
	comments := []comment{
		{PostID: 1, Content: "很好的入门文章！"},
		{PostID: 1, Content: "学到了很多，感谢分享"},
		{PostID: 1, Content: "希望能出进阶版"},
		{PostID: 2, Content: "钩子函数讲解得很清晰"},
		{PostID: 3, Content: "对实际项目很有帮助"},
		{PostID: 4, Content: "微服务架构确实需要好好设计"},
		{PostID: 4, Content: "案例很实用"},
		{PostID: 5, Content: "期待下一章"},
		{PostID: 5, Content: "基础很重要"},
		{PostID: 6, Content: "最佳实践总结得很到位"},
	}

	for i := range comments {
		if err := db.Create(&comments[i]).Error; err != nil {
			t.Logf("创建评论失败: %v", err)
		}
	}

	t.Log("测试数据填充完成")

	// 验证数据
	var userCount int64
	db.Model(&user{}).Count(&userCount)
	t.Logf("用户数量: %d", userCount)

	var postCount int64
	db.Model(&post{}).Count(&postCount)
	t.Logf("文章数量: %d", postCount)

	var commentCount int64
	db.Model(&comment{}).Count(&commentCount)
	t.Logf("评论数量: %d", commentCount)
}

// TestQueryUserWithPostsAndComments 测试题目2：关联查询某个用户发布的所有文章及其评论
func TestQueryUserWithPostsAndComments(t *testing.T) {
	db := testutil.NewTestDB(t, "blog_query.db")

	if err := db.AutoMigrate(&user{}, &post{}, &comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 填充测试数据
	seedTestData(t, db)

	// 查询用户ID为1（张三）的所有文章及其评论
	var u user
	if err := db.Preload("Posts.Comments").First(&u, 1).Error; err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}

	// 验证用户ID
	if u.ID != 1 {
		t.Errorf("期望用户ID为1，实际为%d", u.ID)
	}
	// 验证用户名
	if u.Name != "张三" {
		t.Errorf("期望用户名为'张三'，实际为'%s'", u.Name)
	}
	t.Logf("用户: %s (%s)", u.Name, u.Email)

	// 验证文章数量
	expectedPostCount := 2
	if len(u.Posts) != expectedPostCount {
		t.Errorf("期望文章数量为%d，实际为%d", expectedPostCount, len(u.Posts))
	}
	t.Logf("文章数量: %d", len(u.Posts))

	// 验证每篇文章的评论数量
	for _, p := range u.Posts {
		t.Logf("  - 文章: %s (评论数: %d)", p.Title, len(p.Comments))

		// 根据文章标题验证评论数量
		var expectedCommentCount int
		if p.Title == "Go语言入门" {
			expectedCommentCount = 3
		} else if p.Title == "GORM进阶技巧" {
			expectedCommentCount = 1
		}

		if expectedCommentCount > 0 && len(p.Comments) != expectedCommentCount {
			t.Errorf("文章'%s'期望评论数量为%d，实际为%d", p.Title, expectedCommentCount, len(p.Comments))
		}

		for _, c := range p.Comments {
			t.Logf("    * 评论: %s", c.Content)
		}
	}
}

// TestQueryMostCommentedPost 测试题目2：查询评论数量最多的文章
func TestQueryMostCommentedPost(t *testing.T) {
	db := testutil.NewTestDB(t, "blog_most_commented.db")

	if err := db.AutoMigrate(&user{}, &post{}, &comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 填充测试数据
	seedTestData(t, db)

	// 查询评论数量最多的文章
	var result post
	if err := db.Preload("Comments").Order("comment_count DESC").First(&result).Error; err != nil {
		t.Fatalf("查询最多评论文章失败: %v", err)
	}

	// 验证评论最多的文章ID是1（"Go语言入门"）
	expectedPostID := uint(1)
	if result.ID != expectedPostID {
		t.Errorf("期望评论最多的文章ID为%d，实际为%d", expectedPostID, result.ID)
	}

	// 验证评论数量为3
	expectedCommentCount := 3
	if result.CommentCount != expectedCommentCount {
		t.Errorf("期望评论数量为%d，实际为%d", expectedCommentCount, result.CommentCount)
	}

	t.Logf("评论最多的文章: %s", result.Title)
	t.Logf("评论数量: %d", result.CommentCount)
}

// TestPostHooks 测试题目3：Post模型的钩子函数
func TestPostHooks(t *testing.T) {
	db := testutil.NewTestDB(t, "blog_hooks.db")

	if err := db.AutoMigrate(&user{}, &post{}, &comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 删除旧数据
	db.Exec("DELETE FROM posts")
	db.Exec("DELETE FROM users")

	// 创建测试用户
	u := user{Name: "测试用户", Email: "test@example.com", Password: "password"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}

	// 创建文章，触发AfterCreate钩子
	p := post{UserID: u.ID, Title: "测试文章", Content: "测试内容"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("创建文章失败: %v", err)
	}

	// 检查用户的文章数量是否更新
	var updatedUser user
	if err := db.First(&updatedUser, u.ID).Error; err != nil {
		t.Fatalf("查询用户失败: %v", err)
	}

	// 验证文章数量是否等于1
	expectedPostCount := 1
	if updatedUser.PostCount != expectedPostCount {
		t.Errorf("期望用户文章数量为%d，实际为%d", expectedPostCount, updatedUser.PostCount)
	}

	t.Logf("用户 %s 的文章数量: %d", updatedUser.Name, updatedUser.PostCount)
}

// TestCommentHooks 测试题目3：Comment模型的钩子函数
func TestCommentHooks(t *testing.T) {
	db := testutil.NewTestDB(t, "blog_comment_hooks.db")

	if err := db.AutoMigrate(&user{}, &post{}, &comment{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	// 清除旧数据
	db.Exec("DELETE FROM comments")
	db.Exec("DELETE FROM posts")
	db.Exec("DELETE FROM users")

	// 创建测试用户和文章
	u := user{Name: "测试用户", Email: "test@example.com", Password: "password"}
	if err := db.Create(&u).Error; err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}

	p := post{UserID: u.ID, Title: "测试文章", Content: "测试内容", CommentStatus: "有评论"}
	if err := db.Create(&p).Error; err != nil {
		t.Fatalf("创建文章失败: %v", err)
	}

	// 创建评论，触发AfterCreate钩子
	c := comment{PostID: p.ID, Content: "测试评论"}
	if err := db.Create(&c).Error; err != nil {
		t.Fatalf("创建评论失败: %v", err)
	}

	// 检查文章的评论状态是否更新为"有评论"
	var updatedPost post
	if err := db.First(&updatedPost, p.ID).Error; err != nil {
		t.Fatalf("查询文章失败: %v", err)
	}

	// 验证评论状态是否为"有评论"
	expectedCommentStatus := "有评论"
	if updatedPost.CommentStatus != expectedCommentStatus {
		t.Errorf("期望评论状态为'%s'，实际为'%s'", expectedCommentStatus, updatedPost.CommentStatus)
	}

	t.Logf("文章 '%s' 的评论状态: %s", updatedPost.Title, updatedPost.CommentStatus)

	// 删除评论，触发AfterDelete钩子
	if err := db.Delete(&c).Error; err != nil {
		t.Fatalf("删除评论失败: %v", err)
	}

	// 检查文章的评论状态是否更新为"无评论"
	if err := db.First(&updatedPost, p.ID).Error; err != nil {
		t.Fatalf("查询文章失败: %v", err)
	}

	// 验证评论状态是否为"无评论"
	expectedCommentStatus = "无评论"
	if updatedPost.CommentStatus != expectedCommentStatus {
		t.Errorf("期望评论状态为'%s'，实际为'%s'", expectedCommentStatus, updatedPost.CommentStatus)
	}

	t.Logf("文章 '%s' 的评论状态: %s", updatedPost.Title, updatedPost.CommentStatus)
}
