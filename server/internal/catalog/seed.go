package catalog

// seedOwner — начальный профиль Владельца, пока его нельзя менять в админке.
var seedOwner = Owner{
	Name: "Мария Иванова",
	Bio:  "Разработчик. Помогаю с архитектурой, кодом и карьерой в IT.",
}

// seedMeetingTypes — начальные Типы встреч, пока Владелец не может менять их в админке.
// UUID и Слаги постоянные, чтобы ссылки /book/{slug} переживали перезапуск сервера.
var seedMeetingTypes = []MeetingType{
	{
		ID:              "0b6f3a52-6c1e-4d2a-9f0e-6a1d2c3b4e51",
		Slug:            "znakomstvo",
		Name:            "Знакомство",
		Description:     "Короткий звонок, чтобы познакомиться и понять, чем я могу помочь.",
		DurationMinutes: 15,
	},
	{
		ID:              "5d2c8e71-3a4b-4f6c-8e9d-1b2a3c4d5e62",
		Slug:            "konsultaciya",
		Name:            "Консультация",
		Description:     "Разберём ваш вопрос и наметим, что делать дальше.",
		DurationMinutes: 30,
	},
	{
		ID:              "9a7e4f13-8b2c-4d5e-a6f7-2c3d4e5f6a73",
		Slug:            "razbor-proekta",
		Name:            "Разбор проекта",
		Description:     "Подробно пройдёмся по вашему проекту: архитектура, код, планы.",
		DurationMinutes: 60,
	},
}

// SeedStore создаёт хранилище с начальными данными.
func SeedStore() (*Store, error) {
	return NewStore(seedOwner, seedMeetingTypes)
}
