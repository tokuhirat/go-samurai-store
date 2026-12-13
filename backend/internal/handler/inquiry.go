package handler

import (
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tokuhirat/go-samurai-store/backend/internal/database"
)

// お問い合わせリクエストの構造体
type InquiryRequest struct {
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required,email"`
	Message string `json:"message" binding:"required"`
}

// お問い合わせ一覧用の構造体
type InquiryListItem struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// お問い合わせ情報を新規登録する
func CreateInquiryHandler(c *gin.Context) {
	var req InquiryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("HTTPリクエストボディのバインドエラー: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力内容が正しくありません"})
		return
	}

	// メールアドレスの形式をチェックする
	emailPattern := regexp.MustCompile(`^[a-zA-Z0-9.]+@[a-zA-Z0-9.]+$`)
	if !emailPattern.MatchString(req.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "正しいメールアドレスの形式で入力してください"})
		return
	}

	db := database.GetDB()
	// お問い合わせをデータベースに登録する
	insertQuery := `
		INSERT INTO inquiries (name, email, message)
		VALUES (?, ?, ?)
	`
	_, err := db.Exec(insertQuery, req.Name, req.Email, req.Message)
	if err != nil {
		log.Printf("お問い合わせ登録エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	// 登録成功のレスポンスを返す
	c.JSON(http.StatusOK, gin.H{"message": "お問い合わせ登録が完了しました"})
}

// お問い合わせ一覧を取得する
func ListInquiriesHandler(c *gin.Context) {
	// データベース接続を取得する
	db := database.GetDB()

	// SQL文を実行する
	rows, err := db.Query(`
		SELECT
			id,
			name,
			email,
			message,
			created_at
		FROM inquiries
		ORDER BY created_at DESC
	`)

	if err != nil {
		log.Printf("お問い合わせ一覧の取得エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	defer rows.Close()

	// お問い合わせデータを格納するスライス
	inquiries := []InquiryListItem{}

	// SQL文の実行結果をスキャンする
	for rows.Next() {
		var inquiry InquiryListItem

		// 取得したデータをProductListItem構造体のフィールドにマッピングする
		if err := rows.Scan(
			&inquiry.ID,
			&inquiry.Name,
			&inquiry.Email,
			&inquiry.Message,
			&inquiry.CreatedAt,
		); err != nil {
			log.Printf("お問い合わせデータのスキャンエラー: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
			return
		}

		inquiries = append(inquiries, inquiry)
	}
	if err = rows.Err(); err != nil {
		log.Printf("お問い合わせ一覧データ取得中の行エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	// JSONとしてレスポンスを返す
	c.JSON(http.StatusOK, inquiries)
}
