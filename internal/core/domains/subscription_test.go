package domain

import (
	"testing"
	"time"
)

var msk = time.FixedZone("MSK", 3*60*60)

// Полночь даты по MSK
func day(year int, month time.Month, d int) time.Time {
	return time.Date(year, month, d, 0, 0, 0, 0, msk)
}

// Подписка, оплаченная по date включительно
func paidUntil(date time.Time, anchor int) Subscription {
	return Subscription{
		ExpiresAt: date.AddDate(0, 0, 1),
		AnchorDay: anchor,
	}
}

func TestSubscription_Extend(t *testing.T) {
	now := time.Date(2026, time.December, 3, 15, 0, 0, 0, msk)
	notified := now.Add(-time.Hour)

	testCases := []struct {
		name          string
		sub           Subscription
		duration      Duration
		wantPaidUntil time.Time
		wantAnchor    int
	}{
		{
			name:          "новая подписка, 1 месяц",
			sub:           NewSubscription(1, now),
			duration:      Duration{Months: 1},
			wantPaidUntil: day(2027, time.January, 3),
			wantAnchor:    3,
		},
		{
			name:          "новая подписка, 3 месяца",
			sub:           NewSubscription(1, now),
			duration:      Duration{Months: 3},
			wantPaidUntil: day(2027, time.March, 3),
			wantAnchor:    3,
		},
		{
			name:          "новая подписка, 12 месяцев",
			sub:           NewSubscription(1, now),
			duration:      Duration{Months: 12},
			wantPaidUntil: day(2027, time.December, 3),
			wantAnchor:    3,
		},
		{
			name:          "новая подписка, 7 дней - якорь переносится",
			sub:           NewSubscription(1, now),
			duration:      Duration{Days: 7},
			wantPaidUntil: day(2026, time.December, 10),
			wantAnchor:    10,
		},
		{
			name:          "действующая: продление от даты окончания, а не от сегодня",
			sub:           paidUntil(day(2026, time.December, 20), 20),
			duration:      Duration{Months: 1},
			wantPaidUntil: day(2027, time.January, 20),
			wantAnchor:    20,
		},
		{
			name:          "якорь 31 в коротком месяце - последний день месяца",
			sub:           paidUntil(day(2027, time.January, 31), 31),
			duration:      Duration{Months: 1},
			wantPaidUntil: day(2027, time.February, 28),
			wantAnchor:    31,
		},
		{
			name:          "после февраля якорь 31 возвращается",
			sub:           paidUntil(day(2027, time.February, 28), 31),
			duration:      Duration{Months: 1},
			wantPaidUntil: day(2027, time.March, 31),
			wantAnchor:    31,
		},
		{
			name:          "якорь 31, 2 месяца через февраль",
			sub:           paidUntil(day(2027, time.January, 31), 31),
			duration:      Duration{Months: 2},
			wantPaidUntil: day(2027, time.March, 31),
			wantAnchor:    31,
		},
		{
			name:          "истёкшая: считаем от сегодня, якорь - сегодняшний день",
			sub:           paidUntil(day(2026, time.October, 15), 15),
			duration:      Duration{Months: 1},
			wantPaidUntil: day(2027, time.January, 3),
			wantAnchor:    3,
		},
		{
			name:          "оплачено по вчера - тоже истёкшая",
			sub:           paidUntil(day(2026, time.December, 2), 2),
			duration:      Duration{Days: 1},
			wantPaidUntil: day(2026, time.December, 4),
			wantAnchor:    4,
		},
		{
			name:          "оплачено по сегодня - продление от сегодня",
			sub:           paidUntil(day(2026, time.December, 3), 3),
			duration:      Duration{Days: 1},
			wantPaidUntil: day(2026, time.December, 4),
			wantAnchor:    4,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.sub.Notified3DayAt = &notified
			tc.sub.Notified1DayAt = &notified

			got := tc.sub.Extend(tc.duration, now)

			if gotPaid := got.PaidUntil(msk); !gotPaid.Equal(tc.wantPaidUntil) {
				t.Errorf("PaidUntil = %s, want %s",
					gotPaid.Format(time.DateOnly), tc.wantPaidUntil.Format(time.DateOnly))
			}
			if got.AnchorDay != tc.wantAnchor {
				t.Errorf("AnchorDay = %d, want %d", got.AnchorDay, tc.wantAnchor)
			}
			if got.Notified3DayAt != nil || got.Notified1DayAt != nil {
				t.Errorf("notifications not reset")
			}
			if !got.UpdatedAt.Equal(now) {
				t.Errorf("UpdatedAt = %s, want %s", got.UpdatedAt, now)
			}
		})
	}
}
