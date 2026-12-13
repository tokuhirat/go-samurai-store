package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/tokuhirat/go-samurai-store/backend/internal/database"
)

func currentUserClaims(c *gin.Context, action string) (*JWTCustomClaims, bool) {
	userClaims, exists := c.Get("user")
	if !exists {
		log.Printf("%s: ユーザー情報がコンテキストにありません", c.HandlerName())
		c.JSON(http.StatusUnauthorized, gin.H{"error": action + "にはログインが必要です"})
		return nil, false
	}
	claims, ok := userClaims.(*JWTCustomClaims)
	if !ok {
		log.Printf("%s: ユーザー情報の型アサーションに失敗しました", c.HandlerName())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return nil, false
	}
	return claims, true
}

func productIDParam(c *gin.Context) (int, bool) {
	productID, err := strconv.Atoi(c.Param("productId"))
	if err != nil || productID <= 0 {
		log.Printf("%s: 不正な商品ID形式です: %q", c.HandlerName(), c.Param("productId"))
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品IDが不正です"})
		return 0, false
	}
	return productID, true
}

// お気に入り商品一覧を取得
func ListFavoritesHandler(c *gin.Context) {
	claims, ok := currentUserClaims(c, "お気に入り商品の取得")
	if !ok {
		return
	}
	userID := claims.UserID

	db := database.GetDB()
	query := `
		SELECT
			p.id,
			p.name,
			p.price,
			p.stock,
			p.image_url,
			p.updated_at
		FROM favorites AS f
		JOIN products AS p ON p.id = f.product_id
		WHERE f.user_id = ?
		ORDER BY f.created_at DESC
	`
	rows, err := db.Query(query, userID)
	if err != nil {
		log.Printf("お気に入り一覧取得エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "お気に入り一覧取得に失敗しました"})
		return
	}
	defer rows.Close()

	products := []ProductListItem{}
	for rows.Next() {
		var p ProductListItem
		var imageUrl sql.NullString
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Price,
			&p.Stock,
			&imageUrl,
			&p.UpdatedAt,
		); err != nil {
			log.Printf("お気に入りデータのスキャンエラー: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
			return
		}
		if imageUrl.Valid {
			p.ImageURL = &imageUrl.String
		}
		products = append(products, p)
	}
	if err = rows.Err(); err != nil {
		log.Printf("お気に入り一覧データ取得中の行エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}

	c.JSON(http.StatusCreated, products)
}

// 商品をお気に入りに追加
func AddFavoriteHandler(c *gin.Context) {
	claims, ok := currentUserClaims(c, "お気に入りの登録")
	if !ok {
		return
	}
	userID := claims.UserID

	var req struct {
		ProductID int `json:"productId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("HTTPリクエストボディのバインドエラー: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "入力内容が正しくありません"})
		return
	}

	db := database.GetDB()
	query := `
		INSERT INTO favorites (product_id, user_id)
		VALUES (?, ?)
	`
	_, err := db.Exec(query, req.ProductID, userID)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			// 登録済み
			c.JSON(http.StatusCreated, gin.H{"message": "すでにお気に入りに登録されています"})
			return
		}
		log.Printf("お気に入り登録エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	// 登録成功のレスポンスを返す
	c.JSON(http.StatusCreated, gin.H{"message": "お気に入りを登録しました"})
}

// 特定の商品がお気に入りに登録済みかどうか確認
func GetFavoriteStatusHandler(c *gin.Context) {
	claims, ok := currentUserClaims(c, "お気に入り状態の取得")
	if !ok {
		return
	}
	userID := claims.UserID

	productID, ok := productIDParam(c)
	if !ok {
		return
	}

	db := database.GetDB()
	var isFavorite bool
	err := db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM favorites WHERE user_id = ? AND product_id = ?)",
		userID, productID,
	).Scan(&isFavorite)
	if err != nil {
		log.Printf("お気に入り取得エラー: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "お気に入り取得に失敗しました"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"isFavorite": isFavorite})

}

// 商品をお気に入りから削除
func RemoveFavoriteHandler(c *gin.Context) {
	claims, ok := currentUserClaims(c, "お気に入り商品の削除")
	if !ok {
		return
	}
	userID := claims.UserID
	productID, ok := productIDParam(c)
	if !ok {
		return
	}

	db := database.GetDB()
	deleteQuery := "DELETE FROM favorites WHERE user_id = ? AND product_id = ?"
	_, err := db.Exec(deleteQuery, userID, productID)
	if err != nil {
		log.Printf("お気に入り削除エラー (product_ID=%d): %v", productID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "サーバーエラーが発生しました"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "お気に入りから削除しました"})
}
