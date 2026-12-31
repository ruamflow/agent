# ออกรุ่น

เจ้าของโปรเจกต์อนุมัติเองทุกครั้ง CI สร้างได้แค่ฉบับร่าง

## ครั้งแรกครั้งเดียว

1. สร้างกุญแจเซ็นรุ่นในเครื่องของเจ้าของ แล้วสำรองไฟล์ไว้ที่ปลอดภัย ห้ามส่งให้ใคร ถ้าหาย โปรแกรมที่แจกไปแล้วจะอัปเดตเองไม่ได้อีก

```bash
go run ./tools/sign keygen ~/ruamflow-release.key
```

2. ใส่กุญแจสาธารณะที่ขึ้นบนจอในตัวแปร `UPDATE_PUBLIC_KEY` ของ repo ถ้าไม่ใส่ CI จะไม่สร้างรุ่นให้

```bash
gh variable set UPDATE_PUBLIC_KEY -R ruamflow/agent
```

3. ก่อนเผยแพร่รุ่นแรก เปิด repo เป็นสาธารณะ (Settings > General > Danger Zone) แล้วเปิด Private vulnerability reporting (Settings > Advanced Security) โค้ด issue PR และ log ของ CI ทั้งหมดจะเห็นได้ทุกคน

## ทุกครั้ง

ตัวอย่างนี้ใช้ 0.9.1

1. เขียน `docs/releases/0.9.1.md` แล้วรวมเข้า `main`
2. ติด tag บน `main` แล้วรอ CI สร้างฉบับร่าง ประมาณ 10 นาที

```bash
git tag v0.9.1 origin/main && git push origin v0.9.1
```

3. โหลดไฟล์จากฉบับร่าง แล้วลองติดตั้งกับเครื่องจริงตาม [hardware-tests.md](hardware-tests.md)

```bash
gh release download v0.9.1 -R ruamflow/agent -D ~/Downloads/ruamflow-0.9.1
```

4. เซ็น แล้วแนบ `SHA256SUMS` กับ `SHA256SUMS.sig` เข้าฉบับร่าง ถ้าไม่มีสองไฟล์นี้ โปรแกรมจะไม่ยอมติดตั้งรุ่นใหม่

```bash
go run ./tools/sign sums ~/ruamflow-release.key ~/Downloads/ruamflow-0.9.1/ruamflow-agent*
```

```bash
gh release upload v0.9.1 -R ruamflow/agent ~/Downloads/ruamflow-0.9.1/SHA256SUMS ~/Downloads/ruamflow-0.9.1/SHA256SUMS.sig
```

5. เผยแพร่

```bash
gh release edit v0.9.1 -R ruamflow/agent --draft=false
```

agent ถามหารุ่นใหม่จาก GitHub โดยไม่ล็อกอิน จึงเจอรุ่นใหม่ก็ต่อเมื่อ repo เปิดสาธารณะแล้ว อย่าติ๊ก pre-release เพราะ agent จะมองไม่เห็นรุ่นนั้น

## คำเตือนตอนติดตั้ง

| ระบบ | ตอนนี้ | ถ้าไม่อยากให้เตือน |
|---|---|---|
| Windows | SmartScreen เตือน กด More info > Run anyway | ดูหัวข้อถัดไป |
| macOS | ต้องกดอนุญาตที่ System Settings > Privacy & Security | Apple Developer Program ปีละ 99 ดอลลาร์ แล้วใส่ `SIGN_APP` กับ `SIGN_PKG` ให้ `packaging/macos/build.sh` และส่งตรวจกับ Apple (notarize) |
| Ubuntu | ไม่เตือน | |

## ลายเซ็น Windows

ตอนนี้ยังไม่เซ็น (A-18) ผลคือ

- SmartScreen เตือนตอนเปิดไฟล์ที่โหลดจากเว็บ และเริ่มนับความน่าเชื่อถือใหม่ทุกรุ่น
- Windows 11 ที่เปิด Smart App Control อาจไม่ยอมให้เปิดเลย
- การอัปเดตจากในโปรแกรมยังตรวจว่าเป็นไฟล์ของเราด้วยกุญแจ Ed25519

| ทาง | ใช้ได้ไหม (ตรวจเมื่อ 31 ธ.ค. 2569) |
|---|---|
| [SignPath Foundation](https://signpath.org/terms) | ฟรี สมัครแล้วไม่ผ่านเมื่อ 30 ธ.ค. 2569 เพราะโครงการยังไม่เป็นที่รู้จัก สมัครใหม่ได้ |
| [Azure Artifact Signing](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart) | ไม่ได้ ไทยไม่อยู่ในรายชื่อประเทศ |
| [Certum Open Source](https://certum.store/open-source-code-signing-on-simplysign.html) | 58 ดอลลาร์ เฉพาะบุคคล ต้องส่งบัตรและบิลค่าสาธารณูปโภค [เพิกถอนถ้าใช้กับซอฟต์แวร์ที่จำหน่ายเชิงพาณิชย์](https://support.certum.eu/en/code-signing-required-documents/) ต้องถามก่อนว่ารับคนไทยและกรณีของเราหรือไม่ |
| ใบรับรอง OV ทั่วไป | [ราว 150–300 ดอลลาร์ต่อปี](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options) กุญแจต้องอยู่ในอุปกรณ์เฉพาะ |
| Microsoft Store | Store เซ็นให้ฟรีเฉพาะ MSIX ต้องทำตัวติดตั้งใหม่ ยังไม่ได้ลองว่าโปรแกรมทำงานได้ครบ |

เซ็นแล้วคำเตือน[ไม่ได้หายทันที](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation) ต้องมีคนติดตั้งสะสมก่อน แต่จะเห็นชื่อผู้ออก และความน่าเชื่อถือสะสมข้ามรุ่นได้
