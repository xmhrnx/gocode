package chat

// noticeRow shows an error or status line that isn't sent to the model.
type noticeRow struct {
	rowBase
	notice notice
}

func newNoticeRow(n notice) *noticeRow { return &noticeRow{notice: n} }

func (r *noticeRow) version() int { return 0 }
