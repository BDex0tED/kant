package telegram

import (
	"context"
	"fmt"
	"log"

	"github.com/bdex0ted/kant/internal/ai"
	"gopkg.in/telebot.v3"
)

type BotHandlers struct {
	bot       *telebot.Bot
	aiService ai.Service
}

func NewBotHandlers(b *telebot.Bot, aiService ai.Service) *BotHandlers {
	return &BotHandlers{
		bot:       b,
		aiService: aiService,
	}
}

func (h *BotHandlers) Register() {
	h.bot.Handle("/start", h.HandleStart)
	h.bot.Handle(telebot.OnPhoto, h.HandlePhoto)
	h.bot.Handle(telebot.OnVoice, h.HandleVoice)
}

func (h *BotHandlers) HandleStart(c telebot.Context) error {
	log.Printf("Received /start from %d", c.Sender().ID)

	welcome := "Welcome to DiaBot Food Analyzer! 🍽️\n\n" +
		"Just send me a photo of your meal (or a voice description) and I'll estimate the proteins, fats, carbohydrates, and calories for you!"

	err := c.Send(welcome, &telebot.SendOptions{ParseMode: telebot.ModeHTML})
	if err != nil {
		log.Printf("Error sending /start response: %v", err)
	}
	return err
}



func (h *BotHandlers) HandlePhoto(c telebot.Context) error {
	ctx := context.Background()
	msg, _ := c.Bot().Send(c.Recipient(), "Analyzing your meal image with Gemini... 📸")

	// Download Photo
	photo := c.Message().Photo
	file, err := c.Bot().FileByID(photo.FileID)
	if err != nil {
		return c.Send("Failed to fetch photo.")
	}
	reader, err := c.Bot().File(&file)
	if err != nil {
		return c.Send("Failed to download photo.")
	}
	defer reader.Close()

	imgData := make([]byte, file.FileSize)
	_, _ = reader.Read(imgData)

	// Estimate Macros
	macros, err := h.aiService.EstimateFromImage(ctx, imgData, "image/jpeg")
	if err != nil || macros == nil {
		c.Bot().Edit(msg, "Failed to analyze meal using Gemini AI.")
		return err
	}

	response := fmt.Sprintf("🍽️ **Food Analysis:**\n\n")
	response += fmt.Sprintf("⚖️ Вес: **%.0fg**\n", macros.Weight)
	response += fmt.Sprintf("🔥 Калории: **%.0f kcal**\n", macros.Calories)
	response += fmt.Sprintf("🥩 Белки: **%.0fg**\n", macros.Proteins)
	response += fmt.Sprintf("🥑 Жиры: **%.0fg**\n", macros.Fats)
	response += fmt.Sprintf("🍞 Углеводы: **%.0fg**\n\n", macros.Carbs)
	response += fmt.Sprintf("_Примечание: %s_", macros.Notes)

	c.Bot().Delete(msg)
	return c.Send(response, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
}

func (h *BotHandlers) HandleVoice(c telebot.Context) error {
	ctx := context.Background()
	msg, _ := c.Bot().Send(c.Recipient(), "Listening to your voice memo with Gemini... 🎙️")

	// Download Voice Memo
	voice := c.Message().Voice
	file, err := c.Bot().FileByID(voice.FileID)
	if err != nil {
		return c.Send("Failed to fetch voice memo.")
	}
	reader, err := c.Bot().File(&file)
	if err != nil {
		return c.Send("Failed to download voice memo.")
	}
	defer reader.Close()

	audioData := make([]byte, file.FileSize)
	_, _ = reader.Read(audioData)

	// Estimate Macros
	macros, err := h.aiService.EstimateFromAudio(ctx, audioData, "audio/ogg")
	if err != nil || macros == nil {
		c.Bot().Edit(msg, "Failed to analyze voice memo using Gemini AI.")
		return err
	}

	response := fmt.Sprintf("🎙️ **Food Analysis:**\n\n")
	response += fmt.Sprintf("⚖️ Вес: **%.0fg**\n", macros.Weight)
	response += fmt.Sprintf("🔥 Калории: **%.0f kcal**\n", macros.Calories)
	response += fmt.Sprintf("🥩 Белки: **%.0fg**\n", macros.Proteins)
	response += fmt.Sprintf("🥑 Жиры: **%.0fg**\n", macros.Fats)
	response += fmt.Sprintf("🍞 Углеводы: **%.0fg**\n\n", macros.Carbs)
	response += fmt.Sprintf("_Примечание: %s_", macros.Notes)

	c.Bot().Delete(msg)
	return c.Send(response, &telebot.SendOptions{ParseMode: telebot.ModeMarkdown})
}


