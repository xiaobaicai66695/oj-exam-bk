package exam_account

type Account struct {
	ID             int64
	Account        string
	Password       string
	StudentId      string `gorm:"column:student_id"`
	MorningScore   int64  `gorm:"column:morning_score"`
	AfternoonScore int64  `gorm:"column:afternoon_score"`
}

func (Account) TableName() string {
	return "exam_account"
}
