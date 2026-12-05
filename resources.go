package skeleton

import (
	"github.com/gofiber/fiber/v3"
	"github.com/nicolasbonnici/gorest/crud"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/processor"
	"github.com/nicolasbonnici/gorest/rbac"
	"github.com/nicolasbonnici/gorest/router"
)

type ItemResource struct {
	processor processor.Processor[Item, ItemCreateDTO, ItemUpdateDTO, ItemResponseDTO]
}

const itemsPath = "/api/skeleton"

func RegisterItemRoutes(r fiber.Router, db database.Database, config *Config) {
	itemCRUD := crud.New[Item](db)
	hooks := NewItemHooks()
	converter := &ItemConverter{}

	fieldMapping := map[string]string{
		"id":          "id",
		"name":        "name",
		"description": "description",
		"user_id":     "user_id",
		"active":      "active",
		"created_at":  "created_at",
		"updated_at":  "updated_at",
	}

	proc := processor.New(processor.ProcessorConfig[Item, ItemCreateDTO, ItemUpdateDTO, ItemResponseDTO]{
		DB:                 db,
		CRUD:               itemCRUD,
		Converter:          converter,
		PaginationLimit:    config.PaginationLimit,
		PaginationMaxLimit: min(config.MaxPaginationLimit, config.MaxItems),
		FieldMap:           fieldMapping,
		AllowedFields:      []string{"id", "name", "description", "user_id", "active", "created_at", "updated_at"},
	}).
		WithCreateHook(hooks.CreateHook).
		WithUpdateHook(hooks.UpdateHook).
		WithDeleteHook(hooks.DeleteHook).
		WithGetByIDHook(hooks.GetByIDHook).
		WithGetAllHook(hooks.GetAllHook)

	res := &ItemResource{
		processor: proc,
	}

	read := rbac.ReadChain(config.chains())
	write := rbac.WriteChain(db, config.chains())

	router.Mount(r.Get, itemsPath, read, res.GetAll)
	router.Mount(r.Get, itemsPath+"/:id", read, res.GetByID)
	router.Mount(r.Post, itemsPath, write, res.Create)
	router.Mount(r.Put, itemsPath+"/:id", write, res.Update)
	router.Mount(r.Delete, itemsPath+"/:id", write, res.Delete)
}

func (r *ItemResource) Create(c fiber.Ctx) error {
	return r.processor.Create(c)
}

func (r *ItemResource) GetByID(c fiber.Ctx) error {
	return r.processor.GetByID(c)
}

func (r *ItemResource) GetAll(c fiber.Ctx) error {
	return r.processor.GetAll(c)
}

func (r *ItemResource) Update(c fiber.Ctx) error {
	return r.processor.Update(c)
}

func (r *ItemResource) Delete(c fiber.Ctx) error {
	return r.processor.Delete(c)
}
