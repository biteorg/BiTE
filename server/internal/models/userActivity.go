package models

import (
	"database/sql"
	"time"
)

// UserActivitySummary is everything one user has done on BiTE, for the
// full-admin per-person page.
type UserActivitySummary struct {
	ID        string    `gorm:"column:id" json:"id"`
	Name      string    `gorm:"column:name" json:"name"`
	Email     string    `gorm:"column:email" json:"email"`
	Role      string    `gorm:"column:role" json:"role"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`

	// Presence
	SiteVisits     int64      `gorm:"column:site_visits" json:"siteVisits"`
	Logins         int64      `gorm:"column:logins" json:"logins"`
	LastLoginAt    *time.Time `gorm:"column:last_login_at" json:"lastLoginAt"`
	LastVisitAt    *time.Time `gorm:"column:last_visit_at" json:"lastVisitAt"`
	SecondsOnSite  int64      `gorm:"column:seconds_on_site" json:"secondsOnSite"`
	SecondsMaths   int64      `gorm:"column:seconds_maths" json:"secondsMathsWallets"`
	SecondsQuizzes int64      `gorm:"column:seconds_quizzes" json:"secondsQuizzes"`
	SecondsChess   int64      `gorm:"column:seconds_chess" json:"secondsChess"`
	ActiveDays     int64      `gorm:"column:active_days" json:"activeDays"`
	LastSeenAt     *time.Time `gorm:"column:last_seen_at" json:"lastSeenAt"`

	// Quizzes
	QuizzesStarted     int64 `gorm:"column:quizzes_started" json:"quizzesStarted"`
	QuizzesCompleted   int64 `gorm:"column:quizzes_completed" json:"quizzesCompleted"`
	QuestionsAnswered  int64 `gorm:"column:questions_answered" json:"questionsAnswered"`
	CorrectAnswers     int64 `gorm:"column:correct_answers" json:"correctAnswers"`
	SecondsAnswering   int64 `gorm:"column:seconds_answering" json:"secondsAnswering"`
	Certificates       int64 `gorm:"column:certificates" json:"certificates"`
	QuizUnlocksPaid    int64 `gorm:"column:quiz_unlocks_paid" json:"quizUnlocksPaid"`
	QuizUnlockSatsPaid int64 `gorm:"column:quiz_unlock_sats_paid" json:"quizUnlockSatsPaid"`

	// Chess
	ChessRounds int64 `gorm:"column:chess_rounds" json:"chessRounds"`
	ChessWins   int64 `gorm:"column:chess_wins" json:"chessWins"`
	ChessRating *int  `gorm:"column:chess_rating" json:"chessRating"`

	// Maths Wallets
	MWFactsAccepted int64 `gorm:"column:mw_facts_accepted" json:"mwFactsAccepted"`
	MWGuesses       int64 `gorm:"column:mw_guesses" json:"mwGuesses"`
	MWCracks        int64 `gorm:"column:mw_cracks" json:"mwCracks"`
	MWLinkClicks    int64 `gorm:"column:mw_link_clicks" json:"mwLinkClicks"`

	// Rewards (paid = Blink confirmed SUCCESS/ALREADY_PAID)
	QuizRewards             int64  `gorm:"column:quiz_rewards" json:"quizRewards"`
	QuizRewardsPaid         int64  `gorm:"column:quiz_rewards_paid" json:"quizRewardsPaid"`
	QuizRewardsFalselyPaid  int64  `gorm:"column:quiz_rewards_falsely_paid" json:"quizRewardsFalselyPaid"`
	ChessRewards            int64  `gorm:"column:chess_rewards" json:"chessRewards"`
	ChessRewardsPaid        int64  `gorm:"column:chess_rewards_paid" json:"chessRewardsPaid"`
	ChessRewardsFalselyPaid int64  `gorm:"column:chess_rewards_falsely_paid" json:"chessRewardsFalselyPaid"`
	MWPrizesPaid            int64  `gorm:"column:mw_prizes_paid" json:"mwPrizesPaid"`
	MWSatsPaid              int64  `gorm:"column:mw_sats_paid" json:"mwSatsPaid"`
	MWPrizesUnpaid          int64  `gorm:"column:mw_prizes_unpaid" json:"mwPrizesUnpaid"`
	RewardAddress           string `gorm:"column:reward_address" json:"rewardAddress"`
	RewardAddressVerified   bool   `gorm:"column:reward_address_verified" json:"rewardAddressVerified"`
}

// UserActivityEvent is one line of a user's recent activity.
type UserActivityEvent struct {
	Kind   string    `gorm:"column:kind" json:"kind"`
	At     time.Time `gorm:"column:at" json:"at"`
	Title  string    `gorm:"column:title" json:"title"`
	Detail string    `gorm:"column:detail" json:"detail"`
}

// UserActivityDay is visible time on the site for one day (admin pages excluded).
type UserActivityDay struct {
	Day     time.Time `gorm:"column:day" json:"day"`
	Seconds int64     `gorm:"column:seconds" json:"seconds"`
}

const paidSQL = `(info LIKE '%Status:SUCCESS%' OR info LIKE '%Status:ALREADY_PAID%')`

// FindUserActivity returns the summary, or a summary with empty ID if the
// user does not exist.
func (u *User) FindUserActivity(userID string) (UserActivitySummary, error) {
	var s UserActivitySummary
	err := db.Raw(`
		SELECT
			u.id, u.name, u.email, u.role, u."createdAt" AS created_at,
			(SELECT COUNT(*) FROM site_visits WHERE "userID" = @uid)                         AS site_visits,
			(SELECT COUNT(*) FROM sessions WHERE "userID" = @uid)                            AS logins,
			(SELECT MAX("createdAt") FROM sessions WHERE "userID" = @uid)                    AS last_login_at,
			(SELECT MAX("capturedAt") FROM site_visits WHERE "userID" = @uid)                AS last_visit_at,
			(SELECT COALESCE(SUM(seconds), 0) FROM site_times WHERE "userID" = @uid AND area <> 'ADMIN') AS seconds_on_site,
			(SELECT COALESCE(SUM(seconds), 0) FROM site_times WHERE "userID" = @uid AND area = 'MATHS_WALLETS') AS seconds_maths,
			(SELECT COALESCE(SUM(seconds), 0) FROM site_times WHERE "userID" = @uid AND area = 'QUIZZES') AS seconds_quizzes,
			(SELECT COALESCE(SUM(seconds), 0) FROM site_times WHERE "userID" = @uid AND area = 'CHESS') AS seconds_chess,
			(SELECT COUNT(DISTINCT day) FROM site_times WHERE "userID" = @uid AND area <> 'ADMIN') AS active_days,
			(SELECT MAX("lastBeatAt") FROM site_times WHERE "userID" = @uid)                 AS last_seen_at,

			(SELECT COUNT(*) FROM quiz_user_progresses WHERE "userID" = @uid)                AS quizzes_started,
			(SELECT COUNT(*) FROM quiz_user_progresses WHERE "userID" = @uid AND status = 'COMPLETED') AS quizzes_completed,
			(SELECT COUNT(*) FROM attempts WHERE "userID" = @uid)                            AS questions_answered,
			(SELECT COUNT(*) FROM attempts a JOIN answers an ON an.id::text = a."answerID"::text
			   WHERE a."userID" = @uid AND an."isCorrect")                                   AS correct_answers,
			(SELECT COALESCE(SUM(duration), 0) FROM attempt_durations WHERE "userID" = @uid) AS seconds_answering,
			(SELECT COUNT(*) FROM certificate_awardeds WHERE "userID" = @uid)                AS certificates,
			(SELECT COUNT(*) FROM quiz_unlocks WHERE "userID" = @uid AND status = 'PAID')    AS quiz_unlocks_paid,
			(SELECT COALESCE(SUM("amountSats"), 0) FROM quiz_unlocks WHERE "userID" = @uid AND status = 'PAID') AS quiz_unlock_sats_paid,

			(SELECT COUNT(*) FROM chess_puzzle_rounds WHERE "userId" = @uid)                 AS chess_rounds,
			(SELECT COUNT(*) FROM chess_puzzle_rounds WHERE "userId" = @uid AND win)         AS chess_wins,
			(SELECT rating FROM chess_user_puzzle_ratings WHERE "userId" = @uid LIMIT 1)     AS chess_rating,

			(SELECT COUNT(*) FROM maths_wallet_agreements WHERE "userID" = @uid)             AS mw_facts_accepted,
			(SELECT COUNT(*) FROM maths_wallet_attempts WHERE "userID" = @uid)               AS mw_guesses,
			(SELECT COUNT(*) FROM maths_wallet_attempts WHERE "userID" = @uid AND correct)   AS mw_cracks,
			(SELECT COUNT(*) FROM maths_wallet_link_clicks WHERE "userID" = @uid)            AS mw_link_clicks,

			(SELECT COUNT(*) FROM sats_rewards WHERE "userID" = @uid)                        AS quiz_rewards,
			(SELECT COUNT(*) FROM sats_rewards r WHERE r."userID" = @uid AND EXISTS (
			   SELECT 1 FROM sats_reward_operations o WHERE o."satsRewardID"::text = r.id::text AND o.status = 'SUCCESS' AND `+paidSQL+`)) AS quiz_rewards_paid,
			(SELECT COUNT(*) FROM sats_rewards r WHERE r."userID" = @uid AND r.status = 'COMPLETED' AND EXISTS (
			   SELECT 1 FROM sats_reward_operations o WHERE o."satsRewardID"::text = r.id::text AND o.status = 'SUCCESS' AND o.info LIKE '%Status:FAILURE%')) AS quiz_rewards_falsely_paid,
			(SELECT COUNT(*) FROM sats_reward_chess_puzzles WHERE "userID" = @uid)           AS chess_rewards,
			(SELECT COUNT(*) FROM sats_reward_chess_puzzles WHERE "userID" = @uid AND status = 'COMPLETED' AND `+paidSQL+`) AS chess_rewards_paid,
			(SELECT COUNT(*) FROM sats_reward_chess_puzzles WHERE "userID" = @uid AND status = 'COMPLETED' AND info LIKE '%Status:FAILURE%') AS chess_rewards_falsely_paid,
			(SELECT COUNT(*) FROM maths_wallet_payouts WHERE "userID" = @uid AND status = 'COMPLETED') AS mw_prizes_paid,
			(SELECT COALESCE(SUM("amountSats"), 0) FROM maths_wallet_payouts WHERE "userID" = @uid AND status = 'COMPLETED') AS mw_sats_paid,
			(SELECT COUNT(*) FROM maths_wallet_payouts WHERE "userID" = @uid AND status <> 'COMPLETED') AS mw_prizes_unpaid,
			COALESCE((SELECT address FROM sats_reward_addresses WHERE "userID" = @uid
			   ORDER BY "isDefault" DESC, "updatedAt" DESC LIMIT 1), '')                      AS reward_address,
			COALESCE((SELECT "isVerified" FROM sats_reward_addresses WHERE "userID" = @uid
			   ORDER BY "isDefault" DESC, "updatedAt" DESC LIMIT 1), false)                   AS reward_address_verified
		FROM users u
		WHERE u.id = @uid`, sql.Named("uid", userID)).Scan(&s).Error
	return s, err
}

// FindUserActivityTimeline returns the most recent events, newest first.
// Busy activities (answering questions, chess rounds, wallet guesses, page
// visits) are grouped per day so the list stays readable.
func (u *User) FindUserActivityTimeline(userID string, limit int) ([]UserActivityEvent, error) {
	var events []UserActivityEvent
	err := db.Raw(`
		SELECT kind, at, title, detail FROM (
			SELECT 'LOGIN' AS kind, "createdAt" AS at, 'Signed in' AS title,
			       COALESCE("Device", '') AS detail
			FROM sessions WHERE "userID" = ?

			UNION ALL
			SELECT 'VISITS', MAX("capturedAt"), COUNT(*) || ' page visits',
			       left(string_agg(DISTINCT page, ', '), 200)
			FROM site_visits WHERE "userID" = ?
			GROUP BY date_trunc('day', "capturedAt")

			UNION ALL
			SELECT 'QUIZ', MAX(a."createdAt"), 'Answered ' || COUNT(*) || ' questions',
			       COALESCE(MAX(q.title), '')
			FROM attempts a LEFT JOIN quizzes q ON q.id::text = a."quizID"::text
			WHERE a."userID" = ?
			GROUP BY a."quizID", date_trunc('day', a."createdAt")

			UNION ALL
			SELECT 'QUIZ_DONE', p."updatedAt", 'Completed a quiz', COALESCE(q.title, '')
			FROM quiz_user_progresses p LEFT JOIN quizzes q ON q.id::text = p."quizID"::text
			WHERE p."userID" = ? AND p.status = 'COMPLETED'

			UNION ALL
			SELECT 'CERTIFICATE', "createdAt", 'Earned a certificate', ''
			FROM certificate_awardeds WHERE "userID" = ?

			UNION ALL
			SELECT 'UNLOCK', u."updatedAt", 'Unlocked a paid quiz', u."amountSats" || ' sats · ' || COALESCE(q.title, '')
			FROM quiz_unlocks u LEFT JOIN quizzes q ON q.id::text = u."quizID"::text
			WHERE u."userID" = ? AND u.status = 'PAID'

			UNION ALL
			SELECT 'CHESS', MAX("createdAt"), COUNT(*) || ' chess puzzles',
			       COUNT(*) FILTER (WHERE win) || ' won'
			FROM chess_puzzle_rounds WHERE "userId" = ?
			GROUP BY date_trunc('day', "createdAt")

			UNION ALL
			SELECT 'REWARD', r."createdAt", 'Quiz reward',
			       CASE WHEN EXISTS (SELECT 1 FROM sats_reward_operations o WHERE o."satsRewardID"::text = r.id::text AND o.status = 'SUCCESS'
			                          AND (o.info LIKE '%Status:SUCCESS%' OR o.info LIKE '%Status:ALREADY_PAID%')) THEN 'Paid'
			            WHEN r.status = 'COMPLETED' THEN 'Recorded as paid, but Blink refused'
			            ELSE 'Not paid (' || r.status || ')' END
			FROM sats_rewards r WHERE r."userID" = ?

			UNION ALL
			SELECT 'REWARD', MAX("createdAt"), COUNT(*) || ' chess rewards',
			       COUNT(*) FILTER (WHERE status = 'COMPLETED' AND `+paidSQL+`) || ' paid'
			FROM sats_reward_chess_puzzles WHERE "userID" = ?
			GROUP BY date_trunc('day', "createdAt")

			UNION ALL
			SELECT 'MW_FACTS', ag."createdAt", 'Accepted maths facts', COALESCE(w.title, '')
			FROM maths_wallet_agreements ag LEFT JOIN maths_wallets w ON w.id::text = ag."mathsWalletID"::text
			WHERE ag."userID" = ?

			UNION ALL
			SELECT 'MW_GUESS', MAX(at."createdAt"), COUNT(*) || ' wallet guesses',
			       COALESCE(MAX(w.title), '') || CASE WHEN bool_or(at.correct) THEN ' · cracked it!' ELSE '' END
			FROM maths_wallet_attempts at LEFT JOIN maths_wallets w ON w.id::text = at."mathsWalletID"::text
			WHERE at."userID" = ?
			GROUP BY at."mathsWalletID", date_trunc('day', at."createdAt")

			UNION ALL
			SELECT 'MW_PRIZE', p."updatedAt", 'Maths Wallets prize', p."amountSats" || ' sats · ' || p.status
			FROM maths_wallet_payouts p WHERE p."userID" = ?

			UNION ALL
			SELECT 'MW_LINK', "createdAt", 'Opened a learning link', href
			FROM maths_wallet_link_clicks WHERE "userID" = ?
		) e
		WHERE at IS NOT NULL
		ORDER BY at DESC
		LIMIT ?`,
		userID, userID, userID, userID, userID, userID, userID, userID, userID, userID, userID, userID, userID, limit,
	).Scan(&events).Error
	return events, err
}

// FindUserActivityDays returns visible time per day for the last n days.
func (u *User) FindUserActivityDays(userID string, days int) ([]UserActivityDay, error) {
	var out []UserActivityDay
	err := db.Raw(`
		SELECT d::date AS day, COALESCE(SUM(t.seconds), 0) AS seconds
		FROM generate_series(current_date - (? - 1) * interval '1 day', current_date, interval '1 day') AS d
		LEFT JOIN site_times t ON t.day = d::date AND t."userID" = ? AND t.area <> 'ADMIN'
		GROUP BY d
		ORDER BY d`, days, userID).Scan(&out).Error
	return out, err
}
