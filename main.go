package main

import (
	"net/http"

	"github.com/EzequielAS/go-events-api/adapters/storage/in-memory/repository"
	"github.com/EzequielAS/go-events-api/core/domain"
	"github.com/EzequielAS/go-events-api/core/service"
	"github.com/gin-gonic/gin"
)

func getEvents(ctx *gin.Context, eventService *service.EventService) {
	events, err := eventService.ListEvents(ctx)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err.Error())
		return
	}

	ctx.JSON(http.StatusOK, events)
}

func createEvent(ctx *gin.Context, eventService *service.EventService) {
	var event domain.Event
	err := ctx.ShouldBindJSON(&event)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse the data.",
		})
		return
	}

	event.ID = 1
	event.UserId = 1

	eventService.CreateEvent(ctx, &event)

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Event created!",
		"event":   event,
	})
}

func main() {
	server := gin.Default()

	eventRepository := repository.NewEventInMemoryRepository()
	eventService := service.NewEventService(eventRepository)

	server.GET("/events", func(ctx *gin.Context) { getEvents(ctx, eventService) })
	server.POST("/events", func(ctx *gin.Context) { createEvent(ctx, eventService) })

	server.Run(":3333")
}
