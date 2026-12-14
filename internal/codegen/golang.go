package codegen

import "fmt"

func goArtifacts(kind Kind, d templateData) ([]artifact, error) {
	switch kind {
	case KindResource:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/model/%s.go", d.Kebab), Body: goModel},
			{RelPath: fmt.Sprintf("internal/service/%s.go", d.Kebab), Body: goService},
			{RelPath: fmt.Sprintf("internal/handler/%s.go", d.Kebab), Body: goHandler},
			{RelPath: fmt.Sprintf("internal/handler/%s_test.go", d.Kebab), Body: goHandlerTest, IsTest: true},
		}, nil
	case KindController:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/handler/%s.go", d.Kebab), Body: goStandaloneHandler},
			{RelPath: fmt.Sprintf("internal/handler/%s_test.go", d.Kebab), Body: goStandaloneTest, IsTest: true},
		}, nil
	case KindService:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/service/%s.go", d.Kebab), Body: goStandaloneService},
		}, nil
	case KindMiddleware:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/middleware/%s.go", d.FileSlug), Body: goMiddleware},
		}, nil
	case KindDecorator:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/middleware/%s_ctx.go", d.FileSlug), Body: goContextHelper},
		}, nil
	case KindFilter:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/apperror/%s.go", d.FileSlug), Body: goAppError},
		}, nil
	case KindInterceptor:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/response/%s.go", d.FileSlug), Body: goResponseEnvelope},
		}, nil
	case KindMapper:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/mapper/%s.go", d.FileSlug), Body: goMapper},
		}, nil
	case KindPipe:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/validator/%s.go", d.FileSlug), Body: goValidator},
		}, nil
	case KindPagination:
		return []artifact{
			{RelPath: "internal/pagination/pagination.go", Body: goPagination},
		}, nil
	case KindEntity:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/model/%s_entity.go", d.FileSlug), Body: goEntity},
		}, nil
	case KindResolver:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/graphql/%s_resolver.go", d.FileSlug), Body: goResolver},
		}, nil
	case KindProto:
		return []artifact{
			{RelPath: fmt.Sprintf("proto/%s.proto", d.Kebab), Body: commonProto},
		}, nil
	case KindConsumer:
		body := goKafkaConsumer
		if d.Project.MessageQueue == "rabbitmq" {
			body = goRabbitConsumer
		}
		return []artifact{
			{RelPath: fmt.Sprintf("internal/messaging/consumers/%s.go", d.FileSlug), Body: body},
		}, nil
	case KindSchema:
		return []artifact{
			{RelPath: fmt.Sprintf("internal/schema/%s.go", d.FileSlug), Body: goRequestSchema},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported kind %q", kind)
	}
}

const goModel = `package model

type {{.Pascal}} struct {
	ID   string ` + "`json:\"id\"`" + `
	Name string ` + "`json:\"name\" binding:\"required\"`" + `
}
`

const goService = `package service

import (
	"fmt"
	"sync"
	"time"

	"{{.GoModule}}/internal/model"
)

type {{.Pascal}}Service struct {
	mu    sync.RWMutex
	items []model.{{.Pascal}}
}

func New{{.Pascal}}Service() *{{.Pascal}}Service {
	return &{{.Pascal}}Service{}
}

func (s *{{.Pascal}}Service) Create(name string) model.{{.Pascal}} {
	s.mu.Lock()
	defer s.mu.Unlock()
	item := model.{{.Pascal}}{ID: fmt.Sprintf("%d", time.Now().UnixNano()), Name: name}
	s.items = append(s.items, item)
	return item
}

func (s *{{.Pascal}}Service) List() []model.{{.Pascal}} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.{{.Pascal}}, len(s.items))
	copy(out, s.items)
	return out
}

func (s *{{.Pascal}}Service) Get(id string) (model.{{.Pascal}}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.items {
		if item.ID == id {
			return item, true
		}
	}
	return model.{{.Pascal}}{}, false
}

func (s *{{.Pascal}}Service) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, item := range s.items {
		if item.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return true
		}
	}
	return false
}
`

const goHandler = `package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"{{.GoModule}}/internal/service"
)

type {{.Pascal}}Handler struct {
	svc *service.{{.Pascal}}Service
}

func Register{{.Pascal}}Routes(r *gin.Engine) {
	h := &{{.Pascal}}Handler{svc: service.New{{.Pascal}}Service()}
	grp := r.Group("/{{.Kebab}}")
	grp.POST("", h.Create)
	grp.GET("", h.List)
	grp.GET("/:id", h.Get)
	grp.DELETE("/:id", h.Delete)
}

func (h *{{.Pascal}}Handler) Create(c *gin.Context) {
	var body struct {
		Name string ` + "`json:\"name\" binding:\"required\"`" + `
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, h.svc.Create(body.Name))
}

func (h *{{.Pascal}}Handler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.svc.List())
}

func (h *{{.Pascal}}Handler) Get(c *gin.Context) {
	item, ok := h.svc.Get(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "{{.Pascal}} not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *{{.Pascal}}Handler) Delete(c *gin.Context) {
	if !h.svc.Delete(c.Param("id")) {
		c.JSON(http.StatusNotFound, gin.H{"error": "{{.Pascal}} not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
`

const goHandlerTest = `package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func Test{{.Pascal}}List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Register{{.Pascal}}Routes(r)

	req := httptest.NewRequest(http.MethodGet, "/{{.Kebab}}", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
`

const goStandaloneHandler = `package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func {{.Pascal}}(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"resource": "{{.Kebab}}"})
}
`

const goStandaloneTest = `package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func Test{{.Pascal}}Handler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/{{.Kebab}}", {{.Pascal}})

	req := httptest.NewRequest(http.MethodGet, "/{{.Kebab}}", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
`

const goStandaloneService = `package service

type {{.Pascal}}Service struct{}

func New{{.Pascal}}Service() *{{.Pascal}}Service {
	return &{{.Pascal}}Service{}
}
`

const goMiddleware = `package middleware

import "github.com/gin-gonic/gin"

func {{.Pascal}}() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
`

const goContextHelper = `package middleware

import "github.com/gin-gonic/gin"

const {{.Pascal}}Key = "{{.Kebab}}"

func Get{{.Pascal}}(c *gin.Context) (any, bool) {
	return c.Get({{.Pascal}}Key)
}
`

const goAppError = `package apperror

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppError struct {
	Status  int    ` + "`json:\"status\"`" + `
	Message string ` + "`json:\"message\"`" + `
}

func (e *AppError) Error() string { return e.Message }

func NotFound(msg string) *AppError {
	return &AppError{Status: http.StatusNotFound, Message: msg}
}

func BadRequest(msg string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Message: msg}
}

func RespondError(c *gin.Context, err error) {
	if appErr, ok := err.(*AppError); ok {
		c.AbortWithStatusJSON(appErr.Status, appErr)
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, AppError{
		Status:  http.StatusInternalServerError,
		Message: err.Error(),
	})
}
`

const goResponseEnvelope = `package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Envelope[T any] struct {
	Success   bool      ` + "`json:\"success\"`" + `
	Data      T         ` + "`json:\"data\"`" + `
	Timestamp time.Time ` + "`json:\"timestamp\"`" + `
}

func OK[T any](c *gin.Context, data T) {
	c.JSON(http.StatusOK, Envelope[T]{
		Success:   true,
		Data:      data,
		Timestamp: time.Now().UTC(),
	})
}
`

const goMapper = `package mapper

func To{{.Pascal}}DTO[T any](src T) T {
	return src
}
`

const goValidator = `package validator

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BindJSON[T any](c *gin.Context) (T, bool) {
	var body T
	if err := c.ShouldBindJSON(&body); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return body, false
	}
	return body, true
}
`

const goPagination = `package pagination

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Params struct {
	Page   int ` + "`json:\"page\"`" + `
	Limit  int ` + "`json:\"limit\"`" + `
	Offset int ` + "`json:\"offset\"`" + `
}

func Parse(c *gin.Context) Params {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return Params{Page: page, Limit: limit, Offset: (page - 1) * limit}
}
`

const goEntity = `package model

import "time"

type {{.Pascal}}Entity struct {
	ID        string    ` + "`json:\"id\"`" + `
	CreatedAt time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`json:\"updated_at\"`" + `
}
`

const goResolver = `package graphql

import "context"

type {{.Pascal}}Resolver struct{}

func (r *{{.Pascal}}Resolver) Get{{.Pascal}}(ctx context.Context, id string) map[string]string {
	return map[string]string{"id": id, "name": "{{.Kebab}}"}
}
`

const goKafkaConsumer = `package consumers

import (
	"context"
	"log"

	"{{.GoModule}}/internal/messaging"
	"github.com/segmentio/kafka-go"
)

func Start{{.Pascal}}Consumer(ctx context.Context, client *messaging.KafkaClient) {
	client.Consume(ctx, "{{.Kebab}}.events", func(m kafka.Message) error {
		log.Printf("[Kafka:{{.Kebab}}] key=%s value=%s", string(m.Key), string(m.Value))
		return nil
	})
}
`

const goRabbitConsumer = `package consumers

import (
	"context"
	"log"

	"{{.GoModule}}/internal/messaging"
)

func Start{{.Pascal}}Consumer(ctx context.Context, rmq *messaging.RabbitMQ) error {
	return rmq.Consume(ctx, "{{.Kebab}}.events", func(body []byte) error {
		log.Printf("[RabbitMQ:{{.Kebab}}] body=%s", string(body))
		return nil
	})
}
`

const goRequestSchema = `package schema

type Create{{.Pascal}}Request struct {
	Name string ` + "`json:\"name\" binding:\"required,min=1,max=120\"`" + `
}

type Update{{.Pascal}}Request struct {
	Name *string ` + "`json:\"name\" binding:\"omitempty,min=1,max=120\"`" + `
}
`
