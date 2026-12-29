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

ตัวอย่างนี้ใช้ 0.9.0

1. เขียน `docs/releases/0.9.0.md` แล้วรวมเข้า `main`
2. ติด tag บน `main` แล้วรอ CI สร้างฉบับร่าง ประมาณ 10 นาที

```bash
git tag v0.9.0 origin/main && git push origin v0.9.0
```

3. โหลดไฟล์จากฉบับร่าง แล้วลองติดตั้งกับเครื่องจริงตาม [hardware-tests.md](hardware-tests.md)

```bash
gh release download v0.9.0 -R ruamflow/agent -D ~/Downloads/ruamflow-0.9.0
```

4. เซ็น แล้วแนบ `SHA256SUMS` กับ `SHA256SUMS.sig` เข้าฉบับร่าง ถ้าไม่มีสองไฟล์นี้ โปรแกรมจะไม่ยอมติดตั้งรุ่นใหม่

```bash
go run ./tools/sign sums ~/ruamflow-release.key ~/Downloads/ruamflow-0.9.0/ruamflow-agent*
```

```bash
gh release upload v0.9.0 -R ruamflow/agent ~/Downloads/ruamflow-0.9.0/SHA256SUMS ~/Downloads/ruamflow-0.9.0/SHA256SUMS.sig
```

5. เผยแพร่

```bash
gh release edit v0.9.0 -R ruamflow/agent --draft=false
```

agent ถามหารุ่นใหม่จาก GitHub โดยไม่ล็อกอิน จึงเจอรุ่นใหม่ก็ต่อเมื่อ repo เปิดสาธารณะแล้ว อย่าติ๊ก pre-release เพราะ agent จะมองไม่เห็นรุ่นนั้น

## คำเตือนตอนติดตั้ง

| ระบบ | ตอนนี้ | ถ้าไม่อยากให้เตือน |
|---|---|---|
| Windows | SmartScreen เตือน กด More info > Run anyway | [SignPath Foundation](https://signpath.org/terms) เซ็นให้โอเพนซอร์สฟรี สมัครได้หลังออกรุ่นแรก |
| macOS | ต้องกดอนุญาตที่ System Settings > Privacy & Security | Apple Developer Program ปีละ 99 ดอลลาร์ แล้วใส่ `SIGN_APP` กับ `SIGN_PKG` ให้ `packaging/macos/build.sh` และส่งตรวจกับ Apple (notarize) |
| Ubuntu | ไม่เตือน | |
