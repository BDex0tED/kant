package telegram

import (
	"fmt"
	"strings"
)

type Language string

const (
	LangEN Language = "en"
	LangRU Language = "ru"
	LangKY Language = "ky"
)

func ParseLanguage(code string) Language {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "ru", "russian", "русский":
		return LangRU
	case "ky", "kyrgyz", "кыргызча", "кыргыз":
		return LangKY
	default:
		return LangEN
	}
}

type Localizer struct {
	lang Language
}

func NewLocalizer(langCode string) *Localizer {
	return &Localizer{lang: ParseLanguage(langCode)}
}

func (l *Localizer) SelectLanguagePrompt() string {
	return "🌐 *Select your language / Выберите язык / Тилди тандаңыз:*"
}

func (l *Localizer) Welcome(name, userID string) string {
	switch l.lang {
	case LangRU:
		return fmt.Sprintf(
			"👋 Добро пожаловать в *Kant AI Диабет Ассистент*, %s!\n\n"+
				"Я помогу вам анализировать фото еды, рассчитывать углеводы и Хлебные Единицы (ХЕ), а также отправлять данные в Nightscout.\n\n"+
				"📌 *Быстрые команды*:\n"+
				"📸 Отправьте фото еды для мгновенного AI-анализа\n"+
				"🔗 `/nightscout <URL> <API_SECRET>` - Подключить Nightscout\n"+
				"📊 `/analytics` - Статистика углеводов\n"+
				"📜 `/history` - История приемов пищи\n"+
				"🌐 `/language` - Сменить язык\n"+
				"❓ `/help` - Инструкция\n\n"+
				"ID аккаунта: `%s`",
			name, userID,
		)
	case LangKY:
		return fmt.Sprintf(
			"👋 *Kant AI Диабет Ассистентке* кош келиңиз, %s!\n\n"+
				"Мен тамактын сүрөтүн талдап, углеводдорду жана Нан Бирдиктерин (ХЕ) эсептөөгө, ошондой эле Nightscout'ка маалымат жөнөтүүгө жардам берем.\n\n"+
				"📌 *Тез буйруктар*:\n"+
				"📸 Заматта AI-талдоо үчүн тамактын сүрөтүн жөнөтүңүз\n"+
				"🔗 `/nightscout <URL> <API_SECRET>` - Nightscout туташтыруу\n"+
				"📊 `/analytics` - Углеводдор статистикасы\n"+
				"📜 `/history` - Тамактануу тарыхы\n"+
				"🌐 `/language` - Тилди өзгөртүү\n"+
				"❓ `/help` - Колдонмо\n\n"+
				"Аккаунт ID: `%s`",
			name, userID,
		)
	default:
		return fmt.Sprintf(
			"👋 Welcome to *Kant AI Diabetes Assistant*, %s!\n\n"+
				"I help you analyze meal photos, estimate carbs & Bread Units (XE), and log treatments to Nightscout.\n\n"+
				"📌 *Quick Commands*:\n"+
				"📸 Send a meal photo for AI instant analysis\n"+
				"🔗 `/nightscout <URL> <API_SECRET>` - Connect Nightscout\n"+
				"📊 `/analytics` - View carb intake summaries\n"+
				"📜 `/history` - View recent meal history\n"+
				"🌐 `/language` - Change language\n"+
				"❓ `/help` - View usage guide\n\n"+
				"Account ID: `%s`",
			name, userID,
		)
	}
}

func (l *Localizer) Help() string {
	switch l.lang {
	case LangRU:
		return "📖 *Инструкция Kant AI Диабет Ассистента*\n\n" +
			"1️⃣ *Анализ еды*: Загрузите фото блюда. AI распознает продукты, рассчитает вес, углеводы, ХЕ и скорость усвоения.\n" +
			"2️⃣ *Запись в Nightscout*: После анализа нажмите кнопку подтверждения, чтобы автоматически отправить углеводы на ваш сервер Nightscout.\n" +
			"3️⃣ *Подключение Nightscout*: Используйте `/nightscout https://your-site.nightscout.pro ваш_секрет` для связи с сервером.\n" +
			"4️⃣ *Язык*: Используйте `/language` для смены языка бота."
	case LangKY:
		return "📖 *Kant AI Диабет Ассистент Колдонмосу*\n\n" +
			"1️⃣ *Тамакты талдоо*: Тамактын сүрөтүн жүктөңүз. AI азыктарды аныктап, салмагын, углеводун, ХЕ жана сиңүү ылдамдыгын эсептейт.\n" +
			"2️⃣ *Nightscout'ка жазуу*: Талдоодон кийин, Nightscout сервериңизге углеводду жөнөтүү үчүн ырастоо баскычын басыңыз.\n" +
			"3️⃣ *Nightscout туташтыруу*: Серверге туташуу үчүн `/nightscout https://your-site.nightscout.pro сыр сөз` колдонуңуз.\n" +
			"4️⃣ *Тил*: Боттун тилин өзгөртүү үчүн `/language` колдонуңуз."
	default:
		return "📖 *Kant AI Diabetes Assistant Guide*\n\n" +
			"1️⃣ *Meal Analysis*: Upload any meal photo. AI identifies ingredients, estimates weight, carbs, XE, and digestion speed.\n" +
			"2️⃣ *Nightscout Log*: After analysis, click the confirmation button to automatically post carbs to your Nightscout CGM server.\n" +
			"3️⃣ *Nightscout Connection*: Use `/nightscout https://your-site.nightscout.pro your_secret` to connect your server securely.\n" +
			"4️⃣ *Language*: Use `/language` to change bot language."
	}
}

func (l *Localizer) AnalyzingPhoto() string {
	switch l.lang {
	case LangRU:
		return "🔍 *Анализ фото еды с помощью Gemini AI...*"
	case LangKY:
		return "🔍 *Gemini AI аркылуу тамактын сүрөтү талданууда...*"
	default:
		return "🔍 *Analyzing meal photo with Gemini AI...*"
	}
}

func (l *Localizer) LowConfidenceWarning() string {
	switch l.lang {
	case LangRU:
		return "⚠️ *Низкая точность определения (< 60%)\n_Пожалуйста, проверьте параметры вручную._\n\n"
	case LangKY:
		return "⚠️ *Төмөн тактык (< 60%)\n_Сураныч, салмакты өзүңүз текшерип алыңыз._\n\n"
	default:
		return "⚠️ *Low Visual Confidence (< 60%)\n_Please double check measurements manually._\n\n"
	}
}

func (l *Localizer) DigestionSpeedLabel(speed string) string {
	s := strings.ToLower(speed)
	switch l.lang {
	case LangRU:
		switch s {
		case "fast":
			return "быстрая"
		case "slow":
			return "медленная"
		default:
			return "средняя"
		}
	case LangKY:
		switch s {
		case "fast":
			return "тез"
		case "slow":
			return "жай"
		default:
			return "орточо"
		}
	default:
		return strings.Title(s)
	}
}

func (l *Localizer) AnalysisResult(warning, dishName string, weight, carbs, xe, calories, protein, fat float64, speed string, confidence float64) string {
	speedText := l.DigestionSpeedLabel(speed)
	switch l.lang {
	case LangRU:
		return fmt.Sprintf(
			"%s🍽️ *Блюдо*: %s\n"+
				"⚖️ *Оценочный вес*: %.0fг\n"+
				"📊 *Углеводы*: *%.1fг* | 🍞 *Хлебные Единицы (ХЕ)*: *%.1f ХЕ*\n"+
				"🔥 *Калории*: %.0f ккал | 🥩 *Белки*: %.1fг | 🧈 *Жиры*: %.1fг\n"+
				"⏱️ *Скорость усвоения*: %s\n"+
				"🎯 *Уверенность AI*: %.0f%%\n",
			warning, dishName, weight, carbs, xe, calories, protein, fat, speedText, confidence*100,
		)
	case LangKY:
		return fmt.Sprintf(
			"%s🍽️ *Тамак*: %s\n"+
				"⚖️ *Божомолдуу салмагы*: %.0fг\n"+
				"📊 *Углеводдор*: *%.1fг* | 🍞 *Нан Бирдиги (ХЕ)*: *%.1f ХЕ*\n"+
				"🔥 *Калория*: %.0f ккал | 🥩 *Белоктор*: %.1fг | 🧈 *Майлар*: %.1fг\n"+
				"⏱️ *Сиңүү ылдамдыгы*: %s\n"+
				"🎯 *AI ишенимдүүлүгү*: %.0f%%\n",
			warning, dishName, weight, carbs, xe, calories, protein, fat, speedText, confidence*100,
		)
	default:
		return fmt.Sprintf(
			"%s🍽️ *Dish*: %s\n"+
				"⚖️ *Estimated Weight*: %.0fg\n"+
				"📊 *Carbs*: *%.1fg* | 🍞 *Bread Units (XE)*: *%.1f XE*\n"+
				"🔥 *Calories*: %.0f kcal | 🥩 *Protein*: %.1fg | 🧈 *Fat*: %.1fg\n"+
				"⏱️ *Digestion Speed*: %s\n"+
				"🎯 *Confidence Score*: %.0f%%\n",
			warning, dishName, weight, carbs, xe, calories, protein, fat, speedText, confidence*100,
		)
	}
}

func (l *Localizer) BtnAddCarbs(carbs float64) string {
	switch l.lang {
	case LangRU:
		return fmt.Sprintf("➕ Добавить %.1fг углеводов в Nightscout", carbs)
	case LangKY:
		return fmt.Sprintf("➕ Nightscout'ка %.1fг углевод кошуу", carbs)
	default:
		return fmt.Sprintf("➕ Add %.1fg Carbs to Nightscout", carbs)
	}
}

func (l *Localizer) BtnCarbsPosted(carbs float64) string {
	switch l.lang {
	case LangRU:
		return fmt.Sprintf("✅ Добавлено %.1fг углеводов в Nightscout", carbs)
	case LangKY:
		return fmt.Sprintf("✅ Nightscout'ка %.1fг углевод кошулду", carbs)
	default:
		return fmt.Sprintf("✅ Posted %.1fg Carbs to Nightscout", carbs)
	}
}

func (l *Localizer) StatusTreatmentLogged() string {
	switch l.lang {
	case LangRU:
		return "✅ *Статус*: Запись успешно отправлена в Nightscout"
	case LangKY:
		return "✅ *Статус*: Маалымат Nightscout'ка ийгиликтүү жөнөтүлдү"
	default:
		return "✅ *Status*: Treatment logged to Nightscout"
	}
}

func (l *Localizer) LanguageChanged() string {
	switch l.lang {
	case LangRU:
		return "✅ *Язык успешно изменен на Русский!*"
	case LangKY:
		return "✅ *Тил ийгиликтүү Кыргызчага өзгөртүлдү!*"
	default:
		return "✅ *Language successfully changed to English!*"
	}
}

func (l *Localizer) NightscoutConnectUsage() string {
	switch l.lang {
	case LangRU:
		return "⚠️ *Использование*: `/nightscout <URL> <API_SECRET>`\nПример: `/nightscout https://mycgm.herokuapp.com mysecret123`"
	case LangKY:
		return "⚠️ *Колдонуу*: `/nightscout <URL> <API_SECRET>`\nМисалы: `/nightscout https://mycgm.herokuapp.com mysecret123`"
	default:
		return "⚠️ *Usage*: `/nightscout <URL> <API_SECRET>`\nExample: `/nightscout https://mycgm.herokuapp.com mysecret123`"
	}
}

func (l *Localizer) NightscoutConnected() string {
	switch l.lang {
	case LangRU:
		return "✅ *Nightscout успешно подключен!* Ваш API секрет надежно зашифрован."
	case LangKY:
		return "✅ *Nightscout ийгиликтүү туташтырылды!* Сиздин API сыр сөзүңүз коопсуз шифрленди."
	default:
		return "✅ *Nightscout connected successfully!* Your API secret is securely encrypted."
	}
}

func (l *Localizer) HistoryHeader(total int64) string {
	switch l.lang {
	case LangRU:
		return fmt.Sprintf("📜 *История приемов пищи (Всего: %d)*\n\n", total)
	case LangKY:
		return fmt.Sprintf("📜 *Тамактануу тарыхы (Бардыгы: %d)*\n\n", total)
	default:
		return fmt.Sprintf("📜 *Recent Meal History (Total: %d)*\n\n", total)
	}
}

func (l *Localizer) HistoryEmpty() string {
	switch l.lang {
	case LangRU:
		return "📜 Вы еще не сохраняли приемы пищи! Отправьте фото, чтобы начать."
	case LangKY:
		return "📜 Сиз али тамак сактай элексиз! Сүрөт жөнөтүп баштаңыз."
	default:
		return "📜 You haven't logged any meals yet! Send a photo to start."
	}
}

func (l *Localizer) AnalyticsHeader(totalMeals int, totalCarbs, avgCarbs, avgXE float64) string {
	switch l.lang {
	case LangRU:
		return fmt.Sprintf(
			"📊 *Сводка аналитики за 7 дней*\n\n"+
				"🍽️ *Всего приемов пищи*: %d\n"+
				"🍞 *Всего углеводов*: %.1fг\n"+
				"📈 *Среднесуточные углеводы*: %.1fг/день\n"+
				"🥖 *Среднесуточные ХЕ*: %.1f ХЕ/день\n",
			totalMeals, totalCarbs, avgCarbs, avgXE,
		)
	case LangKY:
		return fmt.Sprintf(
			"📊 *7 күндүк аналитикалык сереп*\n\n"+
				"🍽️ *Жалпы тамактануу*: %d\n"+
				"🍞 *Жалпы углевод*: %.1fг\n"+
				"📈 *Орточо суткалык углевод*: %.1fг/күн\n"+
				"🥖 *Орточо суткалык ХЕ*: %.1f ХЕ/күн\n",
			totalMeals, totalCarbs, avgCarbs, avgXE,
		)
	default:
		return fmt.Sprintf(
			"📊 *7-Day Nutrition Analytics Summary*\n\n"+
				"🍽️ *Total Meals Logged*: %d\n"+
				"🍞 *Total Carbs*: %.1fg\n"+
				"📈 *Avg Daily Carbs*: %.1fg/day\n"+
				"🥖 *Avg Daily XE*: %.1f XE/day\n",
			totalMeals, totalCarbs, avgCarbs, avgXE,
		)
	}
}
