# RuamFlow Agent

โปรแกรมเล็กที่อยู่ข้างนาฬิกา ให้หน้าเว็บสั่งเครื่องพิมพ์ ลิ้นชักเก็บเงิน เครื่องอ่านบัตรประชาชน และเครื่องสแกนได้โดยไม่มีหน้าต่างถาม ใช้ร่วมกันได้ทั้ง RuamFlow Clinic และ PharmaFlow ทำงานบน Windows, macOS และ Ubuntu Desktop

**สถานะ: เขียนครบแล้ว แต่ยังไม่ได้ลองกับเครื่องพิมพ์ ลิ้นชัก เครื่องอ่านบัตร และเครื่องสแกนจริง จึงยังไม่ออกรุ่น** ดูรายการที่ต้องลองใน [docs/hardware-tests.md](docs/hardware-tests.md)

![เมนูและหน้าตั้งค่า](docs/mockup/tray.png)

## ลองใช้

ต้องมี Go ตามรุ่นใน `go.mod` บน Ubuntu ต้องลง `libpcsclite-dev` ด้วย

```bash
go run ./cmd/ruamflow-agent
```

ไม่มีเครื่องพิมพ์หรือเครื่องอ่านบัตร ให้ใช้ตัวจำลอง แล้วเปิดลิงก์ที่ขึ้นภายใน 30 วินาที

```bash
go run ./cmd/agent-demo tmp/demo
```

หน้าเว็บตัวอย่างพร้อมโค้ดเรียกใช้อยู่ที่ [examples/web](examples/web)

## เอกสาร

| อยากรู้ | อ่าน |
|---|---|
| ทำอะไร ไม่ทำอะไร สร้างอะไรก่อน | [docs/scope.md](docs/scope.md) |
| ไอคอน เมนู ปิด รีสตาร์ต ตั้งค่า และการติดตั้ง | [docs/tray.md](docs/tray.md) |
| โครงโปรแกรมและการพิมพ์ | [docs/architecture.md](docs/architecture.md) |
| กันเว็บอื่นสั่งพิมพ์ และข้อมูลส่วนตัว | [docs/security.md](docs/security.md) |
| หน้าเว็บเรียกอย่างไร | [api/openapi.yaml](api/openapi.yaml) |
| ลองกับเครื่องจริงอะไรบ้าง | [docs/hardware-tests.md](docs/hardware-tests.md) |
| ออกรุ่นอย่างไร | [docs/release.md](docs/release.md) |
| เลือกอะไรเพราะอะไร | [docs/adr/](docs/adr/README.md) |
| เรื่องที่ตัดสินใจแทนไปก่อน | [docs/assumptions.md](docs/assumptions.md) |
| งานที่ต้องทำ | [milestones](https://github.com/ruamflow/agent/milestones) |

สัญญาอนุญาต [Apache-2.0](LICENSE) ตอนนี้ repo ยังเป็น private จะเปิดสาธารณะก่อนออกรุ่นแรก
