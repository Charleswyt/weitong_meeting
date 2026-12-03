-- 会后跟进持久化。done / remind_at 存在本库；决议正文仍可从纪要同步。
CREATE TABLE meeting_followup (
    id              VARCHAR(64)  NOT NULL,
    appointment_id  BIGINT       NOT NULL,
    kind            VARCHAR(16)  NOT NULL,
    owner_name      VARCHAR(64)  DEFAULT '',
    matter          VARCHAR(512) NOT NULL,
    due_text        VARCHAR(128) DEFAULT '',
    done            TINYINT      DEFAULT 0,
    remind_at       TIMESTAMP    DEFAULT NULL,
    created_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP    DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (appointment_id, id)
);
COMMENT ON TABLE  meeting_followup                IS '会后跟进事项：从纪要同步，完成态与提醒落本库';
COMMENT ON COLUMN meeting_followup.id             IS '事项稳定 id（前端 hash）';
COMMENT ON COLUMN meeting_followup.appointment_id IS '逻辑引用 meeting_appointment.id';
COMMENT ON COLUMN meeting_followup.kind           IS 'resolution 决议 / todo 待办';
COMMENT ON COLUMN meeting_followup.owner_name     IS '责任人显示名，未注明时为空或「未注明」';
COMMENT ON COLUMN meeting_followup.matter         IS '事项正文';
COMMENT ON COLUMN meeting_followup.due_text       IS '时限原文';
COMMENT ON COLUMN meeting_followup.done           IS '1=已跟进 0=未跟进';
COMMENT ON COLUMN meeting_followup.remind_at      IS '提醒时间，空表示未设提醒';
COMMENT ON COLUMN meeting_followup.created_at     IS '创建时间';
COMMENT ON COLUMN meeting_followup.updated_at     IS '更新时间';
