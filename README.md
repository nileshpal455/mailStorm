# mailStorm

**mailStorm** is a lightweight and concurrent email automation tool built in Go.  
It reads recipient data from a CSV file, personalizes each message using Go templates,  
and sends emails concurrently using goroutines and worker pools.

---

## 🚀 Features
- Reads recipients from CSV (`emails.csv`)
- Uses templates (`email.tmpl`) for personalized content
- Concurrent email sending using goroutines
- Modular producer–consumer design
- Highly scalable and efficient

---

## 🧩 Tech Stack
- **Language:** Go (1.25+)
- **Concepts:** Goroutines, Channels, WaitGroups, Templates, CSV I/O

---

## 🏗️ Project Structure
mailStorm/
├── main.go # Orchestrates app flow
├── producer.go # Reads CSV and sends data to channel
├── consumer.go # Receives data and sends emails
├── email.tmpl # Email template
├── emails.csv # Recipient data
├── go.mod # Module definition
└── .gitignore


---

## 🧠 How It Works
1. Producer reads recipients from CSV.  
2. Data flows through a Go channel.  
3. Workers render templates and send emails concurrently.  

---

## 💡 Example Output
To: user1@example.com

Subject: Hello, User 1

Hi User 1,
Thanks,
The mailStorm Team


---

## 🏁 Future Improvements
- Add SMTP support  
- CLI arguments for config  
- Retry and error handling  
- Unit tests

---

Developed by [Nilesh Pal](https://github.com/nileshpal455)
