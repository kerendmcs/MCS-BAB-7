package repositories

import (
	"bab7/entities"
	"database/sql"
)

func InitProj(db *sql.DB) (err error) {
	sql := "INSERT INTO servo (Id, srv_status) VALUES (1, 0)"
	_, err = db.Query(sql)
	return err
}

func GetStatus(db *sql.DB) (result []entities.Servo, err error) {
	sql := "SELECT * FROM servo"
	rows, err := db.Query(sql)
	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var data entities.Servo
		err = rows.Scan(&data.Id, &data.SrvStatus)
		if err != nil {
			return
		}
		result = append(result, data)
	}
	return
}

func UpdateStatus(db *sql.DB, status entities.Servo) (err error) {
	sql := "UPDATE servo SET srv_status = $1 WHERE id = 1"
	_, err = db.Exec(sql, status.SrvStatus)
	return err
}
