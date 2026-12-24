package functions

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// escribe un archivo de texto todas las rutas encontradas en una carpeta
func readfiles(path string) {
	f, err := os.Create("files.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	err = filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			log.Fatal(err)
		}
		//Escribe ruta si esta no es un directorio
		if !info.IsDir() {
			fmt.Println(path)
			_, err = f.WriteString(path + "\n")

			if err != nil {
				log.Fatal(err)
			}

		}

		return nil
	})
	if err != nil {
		fmt.Println(err)
	}
}

// cuenta lineas escritas que tiene un archivo
func lineCounter(r io.Reader) (int, error) {

	var count int
	const lineBreak = '\n'

	buf := make([]byte, bufio.MaxScanTokenSize)

	for {
		bufferSize, err := r.Read(buf)
		if err != nil && err != io.EOF {
			return 0, err
		}

		var buffPosition int
		for {
			i := bytes.IndexByte(buf[buffPosition:], lineBreak)
			if i == -1 || bufferSize == buffPosition {
				break
			}
			buffPosition += i + 1
			count++
		}
		if err == io.EOF {
			break
		}
	}

	return count, nil
}

// copia un intervalo de lineas de un archivo a otro
func copyLines(fname string, from, to int, newFile string) {
	new_file, err := os.Create(newFile)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.Open(fname)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	defer new_file.Close()
	if from > to {
		return
	}
	n := 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		n++
		if n < from {
			continue
		}
		if n > to {
			break
		}
		_, err = new_file.WriteString(scanner.Text() + "\n")
		if err != nil {
			log.Fatal(err)
		}
	}

}

// splitRanges divides n lines into `parts` contiguous 1-based inclusive ranges.
// Empty shards use from > to so copyLines writes an empty file.
func splitRanges(n, parts int) [][2]int {
	ranges := make([][2]int, parts)
	if parts <= 0 {
		return ranges
	}
	if n <= 0 {
		for i := 0; i < parts; i++ {
			ranges[i] = [2]int{1, 0}
		}
		return ranges
	}
	base := n / parts
	rem := n % parts
	start := 1
	for i := 0; i < parts; i++ {
		size := base
		if i < rem {
			size++
		}
		if size == 0 {
			ranges[i] = [2]int{1, 0}
			continue
		}
		ranges[i] = [2]int{start, start + size - 1}
		start += size
	}
	return ranges
}

// crea los archivos con las rutas a ser procesadas por cada uno de los nucleos
func MakeFiles(path string) {
	readfiles(path)
	file, err := os.Open("files.txt")
	if err != nil {
		fmt.Println(err)
	}
	defer file.Close()
	lines, err2 := lineCounter(file)
	if err2 != nil {
		fmt.Println(err)
	}
	fmt.Println("lineas:", lines)
	ranges := splitRanges(lines, 4)
	fmt.Println(ranges)
	var filenames [4]string
	filenames[0] = "files1.txt"
	filenames[1] = "files2.txt"
	filenames[2] = "files3.txt"
	filenames[3] = "files4.txt"
	for i := 0; i < 4; i++ {
		fmt.Println("slice: [", ranges[i][0], " : ", ranges[i][1], "], filename: ", filenames[i])
		copyLines("files.txt", ranges[i][0], ranges[i][1], filenames[i])
	}

}
