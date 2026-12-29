# ออกรุ่น

เจ้าของโปรเจกต์ทำเองทุกครั้ง CI สร้างได้แค่ฉบับร่าง

## ครั้งแรกครั้งเดียว

1. สร้างกุญแจเซ็นรุ่นในเครื่องของเจ้าของ แล้วสำรองไว้ที่ปลอดภัย ถ้าหาย โปรแกรมที่แจกไปแล้วจะอัปเดตเองไม่ได้อีก

```bash
go run ./tools/sign keygen ~/ruamflow-release.key
```

2. เอากุญแจสาธารณะที่ขึ้นบนจอไปใส่ในตัวแปร `UPDATE_PUBLIC_KEY` ของ repo ถ้าไม่ใส่ โปรแกรมจะแค่พาไปหน้าดาวน์โหลด ไม่ติดตั้งให้

## ทุกครั้ง

1. ติด tag เช่น `v1.0.0` แล้วรอ CI สร้าง release ฉบับร่าง
2. โหลดไฟล์ทั้งหมดจากฉบับร่างลงโฟลเดอร์เปล่า แล้วลองติดตั้งกับเครื่องจริงตาม [hardware-tests.md](hardware-tests.md)
3. เซ็น แล้วแนบ `SHA256SUMS` กับ `SHA256SUMS.sig` เข้าฉบับร่าง

```bash
go run ./tools/sign sums ~/ruamflow-release.key ~/Downloads/release/*
```

4. กดเผยแพร่

agent ถามหารุ่นใหม่จาก GitHub โดยไม่ล็อกอิน จึงเจอรุ่นใหม่ก็ต่อเมื่อ repo เปิดสาธารณะแล้ว

## คำเตือนตอนติดตั้ง

| ระบบ | ตอนนี้ | ถ้าไม่อยากให้เตือน |
|---|---|---|
| Windows | SmartScreen เตือน กด More info > Run anyway | [SignPath Foundation](https://signpath.org/terms) เซ็นให้โอเพนซอร์สฟรี สมัครได้หลังออกรุ่นแรก |
| macOS | ต้องกดอนุญาตที่ System Settings > Privacy & Security | Apple Developer Program ปีละ 99 ดอลลาร์ แล้วใส่ `SIGN_APP` กับ `SIGN_PKG` ให้ `packaging/macos/build.sh` และส่งตรวจกับ Apple (notarize) |
| Ubuntu | ไม่เตือน | |
