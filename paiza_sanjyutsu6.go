package main
import "fmt"
import "math"
import "strconv"
import "os"
import "bufio"
import "strings"

func main(){
    // 自分の得意な言語で
    // Let's チャレンジ！！
    sc := bufio.NewScanner(os.Stdin)
    sc.Scan()
    data := sc.Text()
    array1 := strings.Split(data," ")
    a, _ := strconv.Atoi(array1[0])
    b, _ := strconv.Atoi(array1[1])
    c, _ := strconv.Atoi(array1[2])
    d, _ := strconv.Atoi(array1[3])
    
    ans1 := int(math.Pow(float64((a+b)*c) , 2))
    fmt.Println(ans1 % d)
}