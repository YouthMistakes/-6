package main
import ( "fmt"; "sync"; "time")
type Logger struct {mutex sync.Mutex}
func NewLogger() *Logger {
 return &Logger{}}


func (l *Logger) Log(message string) {
 l.mutex.Lock()
 defer l.mutex.Unlock()
 timestamp := time.Now().Format("2000-01-01 20:31:00")
 fmt.Printf("[%s] %s\n", timestamp, message)}


func (l *Logger) Logf(format string, args ...interface{}) {
 l.mutex.Lock()
 defer l.mutex.Unlock()
 timestamp := time.Now().Format("2000-01-01 20:31:00")
 message := fmt.Sprintf(format, args...)
 fmt.Printf("[%s] %s\n", timestamp, message)}


func worker(id int, logger *Logger, wg *sync.WaitGroup) {
 defer wg.Done()
 for i := 0; i < 5; i++ {
  logger.Logf("ТЦК %d: ухилянт %d", id, i)
  time.Sleep(time.Millisecond * time.Duration(100))
 }
 logger.Logf("ТЦК %d завершили работу", id)}



func main() {
 fmt.Println("Демонстрация потокобезопасного ооггера")
 
 logger := NewLogger()
 var wg sync.WaitGroup
 for i := 1; i <= 3; i++ {
  wg.Add(1)
  go worker(i, logger, &wg)
 }
 wg.Wait()
 logger.Log("Все ТЦК завершили работу")
}