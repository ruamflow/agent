// Package fault holds the errors a web app or a user can act on.
package fault

import "errors"

// Text is a message in both supported languages.
type Text struct {
	TH string `json:"th"`
	EN string `json:"en"`
}

// In returns the text for a language code.
func (t Text) In(lang string) string {
	if lang == "th" {
		return t.TH
	}
	return t.EN
}

// Error is the error body of the API. Clients branch on Code.
type Error struct {
	Code    string `json:"code"`
	Message Text   `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message.EN }

// Is matches on the code, so a stored error equals a fresh one.
func (e *Error) Is(target error) bool {
	var t *Error
	return errors.As(target, &t) && t.Code == e.Code
}

func define(code, th, en string) *Error { return &Error{Code: code, Message: Text{TH: th, EN: en}} }

var (
	Internal   = define("internal", "โปรแกรมทำงานผิดพลาด ลองรีสตาร์ต", "Something went wrong. Try restarting the agent.")
	Invalid    = define("invalid", "ข้อมูลที่ส่งมาไม่ถูกต้อง", "The request is not valid.")
	NotFound   = define("not-found", "ไม่พบรายการนี้", "Not found.")
	Forbidden  = define("forbidden", "เว็บนี้ไม่ได้รับอนุญาต", "This site is not allowed.")
	Unpaired   = define("unpaired", "ยังไม่ได้จับคู่กับเว็บนี้", "This site is not paired.")
	FeatureOff = define("feature-off", "ผู้ใช้ไม่ได้อนุญาตให้เว็บนี้ใช้อุปกรณ์นี้", "The user has not allowed this site to use this device.")
	Paused     = define("paused", "หยุดรับงานชั่วคราว", "The agent is paused.")

	BadCode  = define("bad-code", "รหัสไม่ถูกต้องหรือหมดอายุ", "The code is wrong or has expired.")
	TooMany  = define("too-many", "ใส่รหัสผิดหลายครั้ง ให้ขอรหัสใหม่ที่ไอคอน", "Too many wrong codes. Get a new one from the tray icon.")
	TooLarge = define("too-large", "งานใหญ่เกินไป", "The job is too large.")
	BadImage = define("bad-image", "ภาพเสียหรือสัดส่วนไม่ตรงกับขนาดกระดาษ", "The image is damaged or does not match the paper size.")

	JobMismatch = define("job-mismatch", "เลขงานนี้ใช้กับเอกสารอื่นไปแล้ว", "This job id was used for a different document.")
	JobState    = define("job-state", "งานอยู่ในสถานะที่ทำแบบนี้ไม่ได้", "The job is not in a state that allows this.")
	JobExpired  = define("job-expired", "ค้างเกิน 24 ชั่วโมง จึงลบแล้ว ให้สั่งพิมพ์ใหม่", "Older than 24 hours and removed. Print it again.")
	Interrupted = define("interrupted", "โปรแกรมหยุดระหว่างพิมพ์ ดูกระดาษก่อนพิมพ์ซ้ำ", "Stopped while printing. Check the paper before printing again.")

	NoPrinter       = define("no-printer", "ยังไม่ได้เลือกเครื่องพิมพ์ให้เอกสารนี้", "No printer is chosen for this document.")
	PrinterMissing  = define("printer-missing", "ไม่พบเครื่องพิมพ์นี้", "The printer was not found.")
	PrinterNotReady = define("printer-not-ready", "เครื่องพิมพ์ไม่พร้อม", "The printer is not ready.")
	SizeUnsupported = define("size-unsupported", "ไดรเวอร์ของเครื่องพิมพ์ไม่รับกระดาษขนาดนี้", "The printer driver does not accept this paper size.")
	PrintFailed     = define("print-failed", "ส่งเข้าเครื่องพิมพ์ไม่ได้", "Could not send to the printer.")

	DrawerNotSet = define("drawer-not-set", "ยังไม่ได้ตั้งค่าลิ้นชัก", "The cash drawer is not set up.")
	DrawerFailed = define("drawer-failed", "เปิดลิ้นชักไม่ได้", "Could not open the drawer.")

	NoCardReader   = define("no-card-reader", "ไม่พบเครื่องอ่านบัตร", "No card reader was found.")
	CardReaderBusy = define("card-reader-busy", "โปรแกรมอื่นใช้เครื่องอ่านบัตรอยู่", "Another program is using the card reader.")
	CardUnreadable = define("card-unreadable", "อ่านบัตรไม่ได้ ลองเสียบใหม่", "Could not read the card. Insert it again.")

	ScannerMissing = define("scanner-missing", "ไม่พบเครื่องสแกน", "The scanner was not found.")
	ScannerBusy    = define("scanner-busy", "เครื่องสแกนกำลังทำงาน", "The scanner is busy.")
	ScanFailed     = define("scan-failed", "สแกนไม่ได้ ตรวจว่ากระดาษไม่ติด", "The scan failed. Check for a paper jam.")
)

// From turns any error into one that is safe to show.
func From(err error) *Error {
	var f *Error
	if errors.As(err, &f) {
		return f
	}
	return Internal
}
