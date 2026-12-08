package migrations

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
)

// UpgradeMeetingSchema 同一事务兼容旧库及团队版本已经创建的通讯录。
func UpgradeMeetingSchema(ctx context.Context, db gdb.DB) error {
	return db.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS user_contact (
  OWNER_ID INTEGER NOT NULL,
  CONTACT_ID INTEGER NOT NULL,
  REMARK VARCHAR(64) DEFAULT '',
  CREATED_AT VARCHAR(32) DEFAULT '',
  PRIMARY KEY (OWNER_ID, CONTACT_ID)
)`); err != nil {
			return fmt.Errorf("创建 user_contact: %w", err)
		}
		col, err := tx.GetValue(`SELECT COUNT(*) FROM pragma_table_info('meeting_appointment') WHERE name = 'ENDED_AT' COLLATE NOCASE`)
		if err != nil {
			return err
		}
		if col.Int() == 0 {
			if _, err := tx.Exec(`ALTER TABLE meeting_appointment ADD COLUMN ENDED_AT TIMESTAMP`); err != nil {
				return fmt.Errorf("增加 meeting_appointment.ENDED_AT: %w", err)
			}
		}
		for _, ddl := range []string{
			`CREATE TABLE IF NOT EXISTS meeting_followup (
		id VARCHAR(64) NOT NULL,
		appointment_id INTEGER NOT NULL,
		kind VARCHAR(16) NOT NULL,
		owner_name VARCHAR(64) DEFAULT '',
		matter VARCHAR(512) NOT NULL,
		due_text VARCHAR(128) DEFAULT '',
		done INTEGER DEFAULT 0,
		remind_at DATETIME DEFAULT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (appointment_id, id)
	)`,
			`CREATE INDEX IF NOT EXISTS idx_meeting_followup_remind ON meeting_followup(remind_at)`,
			`CREATE TABLE IF NOT EXISTS chat_file (
			ID INTEGER PRIMARY KEY AUTOINCREMENT,
			MEETING_ID INTEGER NOT NULL,
			USER_ID INTEGER NOT NULL,
			NAME VARCHAR(80) NOT NULL,
			MIME VARCHAR(128) NOT NULL,
			KIND VARCHAR(8) NOT NULL,
			DATA BLOB NOT NULL,
			CREATED_AT VARCHAR(32) DEFAULT ''
		)`,
			`CREATE INDEX IF NOT EXISTS idx_chat_file_created ON chat_file(CREATED_AT)`,
		} {
			if _, err := tx.Exec(ddl); err != nil {
				return fmt.Errorf("升级会后跟进和聊天附件表: %w", err)
			}
		}
		return migrateClassroom(tx)
	})
}
