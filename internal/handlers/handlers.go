package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/ETU-devs/gear-slot-be/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"gorm.io/gorm"
)

type Handler struct {
	DB     *gorm.DB
	Tokens auth.Tokens
}

func fail(c *gin.Context, status int, message string) { c.JSON(status, gin.H{"error": message}) }
func userID(c *gin.Context) uint64                    { return c.MustGet("userID").(uint64) }

// Ограничиваем размер тела и запрещаем неизвестные поля и второй JSON-объект.
func decode(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(dst); err != nil {
		fail(c, 400, "некорректный JSON или неизвестные поля")
		return false
	}
	if err := d.Decode(new(any)); err != io.EOF {
		fail(c, 400, "ожидается один JSON-объект")
		return false
	}
	if err := binding.Validator.ValidateStruct(dst); err != nil {
		fail(c, 400, "проверьте обязательные поля и ограничения длины")
		return false
	}
	return true
}

func pathID(c *gin.Context, invalidMessage string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 || id > 1<<63-1 {
		fail(c, 400, invalidMessage)
		return 0, false
	}
	return id, true
}
