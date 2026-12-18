package handler

import (
	"context"
	"net/http"
	"net/url"

	"github.com/GabrielAugustoNC/url-shortener/shortener"
	"github.com/GabrielAugustoNC/url-shortener/store"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	store *store.RedisStore
}

func New(s *store.RedisStore) *Handler {
	return &Handler{store: s}
}

type shortenRequest struct {
	URL string `json:"url" binding:"required"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var req shortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	// Validate URL
	if _, err := url.ParseRequestURI(req.URL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid url"})
		return
	}

	code, err := shortener.Generate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate code"})
		return
	}

	if err := h.store.Save(context.Background(), code, req.URL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.Request.Host

	c.JSON(http.StatusCreated, gin.H{
		"code":     code,
		"shortUrl": scheme + "://" + host + "/" + code,
		"longUrl":  req.URL,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")

	// Skip API routes caught by this wildcard
	if len(code) > 1 && code[:4] == "/api" {
		c.Next()
		return
	}

	entry, err := h.store.Get(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if entry == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short URL not found"})
		return
	}

	_ = h.store.IncrClicks(context.Background(), code)
	c.Redirect(http.StatusMovedPermanently, entry.LongURL)
}

func (h *Handler) Stats(c *gin.Context) {
	code := c.Param("code")
	entry, err := h.store.Get(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if entry == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, entry)
}

func (h *Handler) ListURLs(c *gin.Context) {
	entries, err := h.store.List(context.Background())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, entries)
}

func (h *Handler) Delete(c *gin.Context) {
	code := c.Param("code")
	if err := h.store.Delete(context.Background(), code); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
