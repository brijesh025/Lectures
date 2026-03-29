package main
import (
	"fmt"
	"os"
)

func main(){
	// Open the file for reading
	file, err := os.Open("example.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()
	// Read the contents of the file
	buffer := make([]byte, 1024)
	n, err := file.Read(buffer)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	fmt.Printf("Read %d bytes: %s\n", n, buffer[:n])

	// read folders
	dir, err := os.Open("../")
	if err != nil {
		fmt.Println("Error opening directory:", err)
		return
	}
	defer dir.Close()
	files, err := dir.Readdirnames(0) // 0 to read all files
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return
	}
	fmt.Println("Files in directory:")
	for _, filename := range files {
		fmt.Println(filename)
	}

}