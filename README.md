# 📘 Belajar Logging dengan Logrus (Golang)

Repository ini berisi pembelajaran logging menggunakan [Logrus](https://github.com/sirupsen/logrus), salah satu logging library populer di Golang.

---

## 🔹 1. Logging Sederhana

```go
logger := logrus.New()
logger.Println("Hello World")
```

**📜 Output (console):**
```
Hello World
```

---

## 🔹 2. Log Level

⚡ Logrus memiliki beberapa level log: `Trace`, `Debug`, `Info`, `Warn`, `Error`, `Fatal`, `Panic`.  
Secara default, Logrus mulai dari level **Info**.

```go
logger := logrus.New()
logger.SetLevel(logrus.DebugLevel)

logger.Trace("Hello Trace")
logger.Debug("Hello Debug")
logger.Info("Hello Info")
logger.Warn("Hello Warn")
logger.Error("Hello Error")
```

**📜 Output (console):**
```
DEBU[0000] Hello Debug
INFO[0000] Hello Info
WARN[0000] Hello Warn
ERRO[0000] Hello Error
```

(`Trace` tidak muncul karena level = Debug)

---

## 🔹 3. 💾 Output ke File

Logrus mendukung redirect output dari console ke file.

```go
file, _ := os.OpenFile("test.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
logger.SetOutput(file)
logger.SetLevel(logrus.DebugLevel)

logger.Debug("Hello Debug")
logger.Info("Hello Info")
```

**📂 File `test.log`:**
```
DEBU[0000] Hello Debug
INFO[0000] Hello Info
```

---

## 🔹 4. 🎨 Formatter (Text / JSON)

Secara default logrus menggunakan format text. Bisa diubah ke **JSON**.

```go
logger.SetFormatter(&logrus.JSONFormatter{})
logger.Info("Hello Info")
logger.Error("Hello Error")
```

**📜 Output (console):**
```json
{"level":"info","msg":"Hello Info","time":"2025-09-29T23:59:59+07:00"}
{"level":"error","msg":"Hello Error","time":"2025-09-29T23:59:59+07:00"}
```

---

## 🔹 5. 🏷️ Field Log

Menambahkan informasi tambahan dalam bentuk `key=value`.

```go
logger.WithField("key", "value").Info("Hello Info")

logger.WithFields(logrus.Fields{
    "key1": "value1",
    "key2": "value2",
}).Info("Hello Multi Field")
```

**📜 Output (console):**
```
INFO[0000] Hello Info    key=value
INFO[0000] Hello Multi Field    key1=value1 key2=value2
```

---

## 🔹 6. 📌 Entry Log

Logrus di balik layar menggunakan `Entry`. Kita bisa buat `Entry` sendiri.

```go
entry := logrus.NewEntry(logger)
entry.WithFields(logrus.Fields{
    "key0": "value0",
    "key1": "value1",
}).Info("Hello Info")
```

**📜 Output (console):**
```
INFO[0000] Hello Info    key0=value0 key1=value1
```

---

## 🔹 7. 🔔 Hook

Hook bisa digunakan untuk aksi tambahan ketika log tertentu muncul (misalnya kirim notifikasi/email). Di trigger sebelum log tertentu di eksekusi

```go
type SampleHook struct{}
func (s *SampleHook) Levels() []logrus.Level {
    return []logrus.Level{logrus.ErrorLevel, logrus.WarnLevel}
}
func (s *SampleHook) Fire(entry *logrus.Entry) error {
    fmt.Println("Sample Hook Fire, kirim ke programmer", entry.Level.String(), entry.Message)
    return nil
}

logger.AddHook(&SampleHook{})
logger.Warn("Hello mau trigger hook")
```

**📜 Output (console):**
```
Sample Hook Fire, kirim ke programmer warn Hello mau trigger hook
WARN[0000] Hello mau trigger hook
```

---

## 🔹 8. 🔁 Singleton Logger

Logrus juga menyediakan **singleton global logger**, jadi tidak perlu bikin instance baru.

```go
logrus.Info("Hello Info")
logrus.Warn("Hello Warn")

logrus.SetFormatter(&logrus.JSONFormatter{})
logrus.Info("Hello Info")
logrus.Warn("Hello Warn")
```

**📜 Output (console):**
```
INFO[0000] Hello Info
WARN[0000] Hello Warn
{"level":"info","msg":"Hello Info","time":"2025-09-29T23:59:59+07:00"}
{"level":"warn","msg":"Hello Warn","time":"2025-09-29T23:59:59+07:00"}
```

---

## 📌 Kesimpulan

✨ Ringkasan fitur Logrus:
- 🆕 `logrus.New()` → membuat logger baru
- 📊 `SetLevel` → menentukan level minimum log
- 💾 `SetOutput` → mengubah tujuan log (console/file)
- 🎨 `SetFormatter` → mengubah format (Text/JSON)
- 🏷️ `WithField / WithFields` → menambahkan metadata
- 🔔 `Hook` → aksi tambahan saat log tertentu dipanggil
- 🔁 `logrus.Info(...)` → singleton global logger

---

🚀 Dengan Logrus, logging di Golang jadi lebih **powerful**, **structured**, dan **fleksibel**.