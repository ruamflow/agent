# RuamFlow Agent

โปรแกรมเล็กที่อยู่ข้างนาฬิกา ให้หน้าเว็บสั่งเครื่องพิมพ์ ลิ้นชักเก็บเงิน เครื่องอ่านบัตรประชาชน และเครื่องสแกนได้โดยไม่มีหน้าต่างถาม ใช้ร่วมกันได้ทั้ง RuamFlow Clinic และ PharmaFlow ทำงานบน Windows, macOS และ Ubuntu Desktop

*A small program next to the clock that lets paired web pages use this computer's printers, cash drawer, Thai ID card reader and scanners. Windows, macOS and Ubuntu Desktop.*

**สถานะ: รุ่นทดลอง ยังไม่ได้ลองกับเครื่องพิมพ์ ลิ้นชัก เครื่องอ่านบัตร และเครื่องสแกนจริง อย่าเพิ่งใช้กับงานประจำ** ดูรายการที่ต้องลองใน [docs/hardware-tests.md](docs/hardware-tests.md)

![หน้าตั้งค่า แท็บเครื่องพิมพ์](docs/images/settings.png)

## ติดตั้ง

ดาวน์โหลดจาก[หน้า Releases](https://github.com/ruamflow/agent/releases) ตัวติดตั้งยังไม่มีลายเซ็นของ Windows และ Apple ระบบจึงเตือนก่อนเปิด

| ระบบ | ทำอย่างไร |
|---|---|
| Windows 10 22H2 ขึ้นไป | เปิดไฟล์ `.exe` ถ้าขึ้นคำเตือน กด More info > Run anyway |
| macOS 13 ขึ้นไป | เปิดไฟล์ `.pkg` แล้วกด Open Anyway ที่ System Settings > Privacy & Security |
| Ubuntu Desktop 24.04 ขึ้นไป | `sudo apt install ./ชื่อไฟล์.deb` |

## ลองจากโค้ด

ต้องมี Go ตามรุ่นใน `go.mod` บน Ubuntu ต้องลง `libpcsclite-dev` ด้วย

```bash
go run ./cmd/ruamflow-agent
```

ไม่มีเครื่องพิมพ์หรือเครื่องอ่านบัตร ให้ใช้ตัวจำลอง เบราว์เซอร์จะเปิดหน้าตัวอย่างให้เอง มีปุ่มเสียบบัตร ถอดบัตร และภาพกระดาษที่พิมพ์ออกมา ตัวจำลองไม่มีไอคอนข้างนาฬิกา

```bash
go run ./cmd/agent-demo tmp/demo
```

![หน้าตัวอย่างกับอุปกรณ์จำลอง](docs/images/example.png)

โค้ดที่เว็บใช้เรียก agent อยู่ที่ [examples/web/agent.js](examples/web/agent.js) ไฟล์เดียว ที่เหลือใน [examples/web](examples/web) คือหน้าตัวอย่าง มีไทยและอังกฤษ

## เอกสาร

| อยากรู้ | อ่าน |
|---|---|
| ทำอะไร ไม่ทำอะไร สร้างอะไรก่อน | [docs/scope.md](docs/scope.md) |
| ไอคอน เมนู ปิด รีสตาร์ต ตั้งค่า และการติดตั้ง | [docs/tray.md](docs/tray.md) |
| โครงโปรแกรมและการพิมพ์ | [docs/architecture.md](docs/architecture.md) |
| กันเว็บอื่นสั่งพิมพ์ และข้อมูลส่วนตัว | [docs/security.md](docs/security.md) |
| หน้าเว็บเรียกอย่างไร | [api/openapi.yaml](api/openapi.yaml) |
| เก็บและส่งข้อมูลอะไร | [docs/privacy.md](docs/privacy.md) |
| แจ้งช่องโหว่ | [SECURITY.md](SECURITY.md) |
| ลองกับเครื่องจริงอะไรบ้าง | [docs/hardware-tests.md](docs/hardware-tests.md) |
| ออกรุ่นอย่างไร | [docs/release.md](docs/release.md) |
| เลือกอะไรเพราะอะไร | [docs/adr/](docs/adr/README.md) |
| เรื่องที่ตัดสินใจแทนไปก่อน | [docs/assumptions.md](docs/assumptions.md) |
| งานที่ต้องทำ | [milestones](https://github.com/ruamflow/agent/milestones) |

## Code signing policy

ตัวติดตั้ง Windows ยังไม่มีลายเซ็น กำลังขอจาก SignPath Foundation

*The Windows installer is not signed yet. We are applying to SignPath Foundation. Once accepted: free code signing provided by [SignPath.io](https://signpath.io), certificate by [SignPath Foundation](https://signpath.org).*

- Committers, reviewers and approvers: [@somprasongd](https://github.com/somprasongd)
- Installers are built only by [GitHub Actions](.github/workflows/release.yml) from this repository, and the approver approves every release by hand
- Privacy policy: [docs/privacy.md](docs/privacy.md). The program asks GitHub once a day for a newer version, which you can turn off. It sends data to other systems only when a site you paired asks for it

สัญญาอนุญาต [Apache-2.0](LICENSE) สัญญาของไลบรารี ฟอนต์ และไอคอนที่ใช้อยู่ในไฟล์ `THIRD_PARTY_LICENCES.txt` ที่ติดตั้งไปกับโปรแกรม
