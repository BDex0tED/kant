package telegram

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/bdex0ted/kant/internal/config"
	"github.com/bdex0ted/kant/internal/domain"
	"go.uber.org/zap"
	tele "gopkg.in/telebot.v3"
)

type BotServer struct {
	bot               *tele.Bot
	userService       domain.UserService
	mealService       domain.MealService
	nightscoutService domain.NightscoutService
	analyticsService  domain.AnalyticsService
	logger            *zap.Logger
}

func NewBotServer(
	cfg config.TelegramConfig,
	userService domain.UserService,
	mealService domain.MealService,
	nightscoutService domain.NightscoutService,
	analyticsService domain.AnalyticsService,
	logger *zap.Logger,
) (*BotServer, error) {
	if cfg.BotToken == "" {
		return nil, fmt.Errorf("telegram: TELEGRAM_BOT_TOKEN is required")
	}

	pref := tele.Settings{
		Token:  cfg.BotToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize telebot: %w", err)
	}

	server := &BotServer{
		bot:               b,
		userService:       userService,
		mealService:       mealService,
		nightscoutService: nightscoutService,
		analyticsService:  analyticsService,
		logger:            logger,
	}

	server.registerHandlers()
	return server, nil
}

func sanitizeMarkdown(s string) string {
	r := strings.NewReplacer(
		"_", "\\_",
		"*", "\\*",
		"`", "\\`",
		"[", "\\[",
		"]", "\\]",
	)
	return r.Replace(s)
}

func (s *BotServer) getUserLocalizer(ctx context.Context, telegramID int64) (*domain.User, *Localizer) {
	user, err := s.userService.GetUserByTelegramID(ctx, telegramID)
	if err != nil || user == nil {
		user, _ = s.userService.RegisterTelegramUser(ctx, telegramID, "", "")
	}

	langCode := "en"
	if user != nil {
		settings, err := s.userService.GetSettings(ctx, user.ID)
		if err == nil && settings != nil && settings.Language != "" {
			langCode = settings.Language
		}
	}

	return user, NewLocalizer(langCode)
}

func (s *BotServer) registerHandlers() {
	s.bot.Handle("/start", s.handleStart)
	s.bot.Handle("/language", s.handleLanguageCommand)
	s.bot.Handle("/help", s.handleHelp)
	s.bot.Handle("/nightscout", s.handleNightscoutConnect)
	s.bot.Handle("/history", s.handleHistory)
	s.bot.Handle("/analytics", s.handleAnalytics)
	s.bot.Handle(tele.OnPhoto, s.handlePhoto)
	s.bot.Handle(tele.OnCallback, s.handleCallback)
}

func (s *BotServer) Start() {
	s.logger.Info("Starting Telegram Bot long poller")
	s.bot.Start()
}

func (s *BotServer) Stop() {
	s.logger.Info("Stopping Telegram Bot poller")
	s.bot.Stop()
}

// handleStart prompts the user to select their language immediately upon joining.
func (s *BotServer) handleStart(c tele.Context) error {
	ctx := context.Background()
	_, err := s.userService.RegisterTelegramUser(ctx, c.Sender().ID, c.Sender().FirstName, c.Sender().LastName)
	if err != nil {
		s.logger.Error("Failed to register Telegram user", zap.Int64("telegram_id", c.Sender().ID), zap.Error(err))
	}

	return s.sendLanguageSelectionMenu(c)
}

func (s *BotServer) handleLanguageCommand(c tele.Context) error {
	return s.sendLanguageSelectionMenu(c)
}

func (s *BotServer) sendLanguageSelectionMenu(c tele.Context) error {
	inlineMenu := &tele.ReplyMarkup{}
	btnEN := inlineMenu.Data("🇬🇧 English", "set_lang", "en")
	btnRU := inlineMenu.Data("🇷🇺 Русский", "set_lang", "ru")
	btnKY := inlineMenu.Data("🇰🇬 Кыргызча", "set_lang", "ky")

	inlineMenu.Inline(
		inlineMenu.Row(btnEN),
		inlineMenu.Row(btnRU),
		inlineMenu.Row(btnKY),
	)

	prompt := "🌐 *Select your language / Выберите язык / Тилди тандаңыз:*"
	return c.Send(prompt, tele.ModeMarkdown, inlineMenu)
}

func (s *BotServer) handleHelp(c tele.Context) error {
	ctx := context.Background()
	_, loc := s.getUserLocalizer(ctx, c.Sender().ID)
	return c.Send(loc.Help(), tele.ModeMarkdown)
}

func (s *BotServer) handleNightscoutConnect(c tele.Context) error {
	ctx := context.Background()
	user, loc := s.getUserLocalizer(ctx, c.Sender().ID)

	args := strings.Fields(c.Text())
	if len(args) < 3 {
		return c.Send(loc.NightscoutConnectUsage(), tele.ModeMarkdown)
	}

	rawURL := args[1]
	apiSecret := args[2]

	if err := s.nightscoutService.Connect(ctx, user.ID, rawURL, apiSecret); err != nil {
		s.logger.Error("Nightscout connect failed via Telegram", zap.Error(err))
		return c.Send(fmt.Sprintf("❌ Connection failed: %v", err))
	}

	return c.Send(loc.NightscoutConnected(), tele.ModeMarkdown)
}

func (s *BotServer) handlePhoto(c tele.Context) error {
	ctx := context.Background()
	user, loc := s.getUserLocalizer(ctx, c.Sender().ID)

	_ = c.Send(loc.AnalyzingPhoto(), tele.ModeMarkdown)

	// Download photo file from Telegram API
	photo := c.Message().Photo
	fileReader, err := s.bot.File(&photo.File)
	if err != nil {
		s.logger.Error("Failed to download Telegram photo", zap.Error(err))
		return c.Send("❌ Failed to download photo from Telegram.")
	}
	defer fileReader.Close()

	imageBytes, err := io.ReadAll(fileReader)
	if err != nil {
		s.logger.Error("Failed to read Telegram photo bytes", zap.Error(err))
		return c.Send("❌ Error reading photo data.")
	}

	// Invoke MealService
	analysis, err := s.mealService.AnalyzeMealPhoto(ctx, user.ID, imageBytes, "image/jpeg")
	if err != nil {
		s.logger.Error("Meal photo analysis failed", zap.Error(err))
		return c.Send(fmt.Sprintf("❌ AI Analysis failed: %v", err))
	}

	warningHeader := ""
	if analysis.IsUncertain {
		warningHeader = loc.LowConfidenceWarning()
	}

	safeDishName := sanitizeMarkdown(analysis.DishName)

	msg := loc.AnalysisResult(
		warningHeader, safeDishName, analysis.TotalWeightGrams,
		analysis.Nutrition.CarbsGrams, analysis.Nutrition.BreadUnitsXE,
		analysis.Nutrition.Calories, analysis.Nutrition.ProteinGrams, analysis.Nutrition.FatGrams,
		analysis.Nutrition.DigestionSpeed, analysis.ConfidenceScore,
	)

	// Create Inline Confirmation Keyboard
	inlineMenu := &tele.ReplyMarkup{}
	btnConfirm := inlineMenu.Data(
		loc.BtnAddCarbs(analysis.Nutrition.CarbsGrams),
		"confirm_ns",
		fmt.Sprintf("%.1f", analysis.Nutrition.CarbsGrams),
		analysis.ID.String(),
	)
	inlineMenu.Inline(inlineMenu.Row(btnConfirm))

	return c.Send(msg, tele.ModeMarkdown, inlineMenu)
}

func (s *BotServer) handleCallback(c tele.Context) error {
	data := c.Callback().Data
	parts := strings.Split(data, "|")
	if len(parts) < 2 {
		return c.Respond(&tele.CallbackResponse{Text: "Unknown action"})
	}

	action := parts[0]

	// Handle Language Selection Callback
	if action == "\fset_lang" && len(parts) >= 2 {
		langCode := parts[1]
		ctx := context.Background()
		user, _ := s.getUserLocalizer(ctx, c.Sender().ID)

		if user != nil {
			settings, err := s.userService.GetSettings(ctx, user.ID)
			if err == nil && settings != nil {
				settings.Language = langCode
				_ = s.userService.UpdateSettings(ctx, settings)
			}
		}

		loc := NewLocalizer(langCode)
		_ = c.Respond(&tele.CallbackResponse{Text: loc.LanguageChanged()})

		safeName := sanitizeMarkdown(c.Sender().FirstName)
		safeID := sanitizeMarkdown(user.ID.String())

		return c.Edit(loc.Welcome(safeName, safeID), tele.ModeMarkdown)
	}

	// Handle Nightscout Carb Treatment Callback
	if action == "\fconfirm_ns" && len(parts) >= 3 {
		carbsStr := parts[1]
		carbs, err := strconv.ParseFloat(carbsStr, 64)
		if err != nil {
			return c.Respond(&tele.CallbackResponse{Text: "Invalid carb amount"})
		}

		ctx := context.Background()
		user, loc := s.getUserLocalizer(ctx, c.Sender().ID)

		if err := s.nightscoutService.PostCarbTreatment(ctx, user.ID, carbs, "Logged via Kant AI Telegram Bot"); err != nil {
			s.logger.Error("Failed to post Nightscout treatment from Telegram callback", zap.Error(err))
			return c.Respond(&tele.CallbackResponse{Text: fmt.Sprintf("❌ Nightscout error: %v", err), ShowAlert: true})
		}

		_ = c.Respond(&tele.CallbackResponse{Text: loc.BtnCarbsPosted(carbs)})

		inlineMenu := &tele.ReplyMarkup{}
		btnDone := inlineMenu.Data(loc.BtnCarbsPosted(carbs), "done")
		inlineMenu.Inline(inlineMenu.Row(btnDone))

		return c.Edit(c.Message().Text+"\n\n"+loc.StatusTreatmentLogged(), tele.ModeMarkdown, inlineMenu)
	}

	return c.Respond(&tele.CallbackResponse{})
}

func (s *BotServer) handleHistory(c tele.Context) error {
	ctx := context.Background()
	user, loc := s.getUserLocalizer(ctx, c.Sender().ID)

	filter := domain.FilterMealOptions{
		UserID: user.ID,
		Limit:  5,
		Offset: 0,
	}

	meals, total, err := s.mealService.GetUserMealHistory(ctx, filter)
	if err != nil {
		return c.Send("❌ Failed to fetch meal history.")
	}

	if len(meals) == 0 {
		return c.Send(loc.HistoryEmpty())
	}

	msg := loc.HistoryHeader(total)
	for i, m := range meals {
		safeDish := sanitizeMarkdown(m.DishName)
		msg += fmt.Sprintf(
			"%d. *%s* (%s)\n   └ 📊 Carbs: %.1fg (%.1f XE) | 🔥 %.0f kcal\n",
			i+1, safeDish, m.CreatedAt.Format("Jan 02 15:04"),
			m.Nutrition.CarbsGrams, m.Nutrition.BreadUnitsXE, m.Nutrition.Calories,
		)
	}

	return c.Send(msg, tele.ModeMarkdown)
}

func (s *BotServer) handleAnalytics(c tele.Context) error {
	ctx := context.Background()
	user, loc := s.getUserLocalizer(ctx, c.Sender().ID)

	analytics, err := s.analyticsService.GetAnalytics(ctx, user.ID, 7)
	if err != nil {
		return c.Send("❌ Failed to calculate analytics.")
	}

	msg := loc.AnalyticsHeader(analytics.TotalMeals, analytics.TotalCarbsGrams, analytics.AverageDailyCarbs, analytics.AverageBreadUnitsXE)
	return c.Send(msg, tele.ModeMarkdown)
}
