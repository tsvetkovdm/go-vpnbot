package domain

type ReminderKind string

const (
	ReminderKindThreeDays ReminderKind = "three_days"
	ReminderKindLastDay   ReminderKind = "last_day"
)

type DueReminder struct {
	TelegramID   int64
	Kind         ReminderKind
	Subscription Subscription
}
