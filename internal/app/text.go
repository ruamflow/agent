package app

import (
	"fmt"

	"github.com/ruamflow/agent/internal/fault"
	"github.com/ruamflow/agent/internal/printer"
)

var (
	textReady    = fault.Text{TH: "พร้อมใช้งาน", EN: "Ready"}
	textStarting = fault.Text{TH: "กำลังเริ่ม…", EN: "Starting…"}
	textBroken   = fault.Text{TH: "โปรแกรมหยุดทำงาน กดรีสตาร์ต", EN: "Stopped working. Choose Restart."}
	textPaused   = fault.Text{TH: "หยุดรับงานชั่วคราว", EN: "Paused"}
	textDraining = fault.Text{TH: "รองานพิมพ์ให้เสร็จแล้วจะปิด…", EN: "Finishing print jobs, then quitting…"}
	textBusy     = fault.Text{TH: "กำลังพิมพ์ %d งาน", EN: "Printing %d job(s)"}
	textStuck    = fault.Text{TH: "มีงานพิมพ์ค้าง %d งาน", EN: "%d print job(s) need attention"}

	menuJobs     = fault.Text{TH: "งานพิมพ์ที่ค้าง (%d)…", EN: "Print jobs on hold (%d)…"}
	menuTest     = fault.Text{TH: "พิมพ์ทดสอบ…", EN: "Print a test page…"}
	menuPair     = fault.Text{TH: "จับคู่กับเว็บ…", EN: "Pair a site…"}
	menuSettings = fault.Text{TH: "ตั้งค่า…", EN: "Settings…"}
	menuPause    = fault.Text{TH: "หยุดรับงานชั่วคราว", EN: "Pause"}
	menuContinue = fault.Text{TH: "รับงานต่อ", EN: "Continue"}
	menuRestart  = fault.Text{TH: "รีสตาร์ต", EN: "Restart"}
	menuUpdate   = fault.Text{TH: "มีรุ่นใหม่ %s…", EN: "Version %s is available…"}
	menuQuit     = fault.Text{TH: "ปิดโปรแกรม", EN: "Quit"}

	askQuit   = fault.Text{TH: "ยังมีงานพิมพ์ %d งานที่ยังไม่เสร็จ", EN: "%d print job(s) are not finished."}
	askWait   = fault.Text{TH: "รอให้เสร็จแล้วปิด", EN: "Finish, then quit"}
	askNow    = fault.Text{TH: "ปิดเลย", EN: "Quit now"}
	askCancel = fault.Text{TH: "ยกเลิก", EN: "Cancel"}
)

var trouble = map[printer.State]fault.Text{
	printer.PaperOut: {TH: "กระดาษหมด", EN: "out of paper"},
	printer.PaperJam: {TH: "กระดาษติด", EN: "paper jam"},
	printer.DoorOpen: {TH: "ฝาเปิดอยู่", EN: "cover open"},
	printer.Offline:  {TH: "ปิดอยู่หรือไม่ได้ต่อ", EN: "offline"},
	printer.Paused:   {TH: "ถูกหยุดชั่วคราว", EN: "paused"},
	printer.Failed:   {TH: "มีปัญหา", EN: "has a problem"},
}

func say(t fault.Text, lang string, args ...any) string {
	if len(args) == 0 {
		return t.In(lang)
	}
	return fmt.Sprintf(t.In(lang), args...)
}
