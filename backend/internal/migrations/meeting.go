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
		return nil
	})
}
