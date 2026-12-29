package object

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func readKey(s string) (string, uint) {
	i := uint(0)
	for ; i < uint(len(s)) && s[i] != ' '; i++ {
	}
	if i != 0 {
		return s[:i], i + 1
	}

	return "", 1
}

func readValue(s string) (string, uint) {
	i := uint(0)
	for ; i < uint(len(s)) && s[i] != '\n'; i++ {
	}

	if i != 0 {
		return s[:i], i + 1
	}

	return "", 0
}

type Signature struct {
	Name  string
	Email string
	Time  time.Time
}

func (s Signature) ToString() string {
	epochMs := s.Time.UnixMilli()
	_, tzOffSec := s.Time.Zone()
	tzOffHour := tzOffSec / 60 / 60
	tzOffMins := (tzOffSec - (tzOffHour * 60 * 60)) / 60
	if tzOffMins < 0 {
		tzOffMins = -tzOffMins
	}

	return fmt.Sprintf("%s <%s> %d %+02d%02d", s.Name, s.Email, epochMs, tzOffHour, tzOffMins)
}

func SignatureFromString(s string) (Signature, error) {
	segments := strings.Split(s, " ")
	name := segments[0]

	fmt.Printf("\t\t<< NAME: %s >>\n", name)

	e := segments[1]
	email := e[1 : len(e)-1]

	epochMsStr := segments[2]
	epochMs, err := strconv.ParseInt(epochMsStr, 10, 64)
	if err != nil {
		return Signature{}, err
	}

	// +HHMM or -HHMM
	tzOffStr := segments[3]
	tz, err := time.Parse("-0700", tzOffStr)
	if err != nil {
		return Signature{}, err
	}

	timestamp := time.UnixMilli(epochMs).In(tz.Location())

	return Signature{
		Name:  name,
		Email: email,
		Time:  timestamp,
	}, nil
}

type CommitObject struct {
	Parents   []ObjectId
	Tree      ObjectId
	Author    Signature
	Committer Signature
	Message   string
	GpgSig    []byte
	GpgSigCrc [3]byte

	// TODO: support non-UTF8 encodings
}

func GpgSigToAsciiArmor(sig []byte, crc24 [3]byte) string {
	b64 := base64.StdEncoding.EncodeToString(sig)
	b64Lines := strings.Builder{}

	for i := 0; i < len(b64); i += 64 {
		b64Lines.WriteRune(' ')
		if i+64 >= len(b64) {
			b64Lines.WriteString(b64[i:])
		} else {
			b64Lines.WriteString(b64[i : i+64])
		}
		b64Lines.WriteRune('\n')
	}

	b64Lines.WriteRune(' ')
	b64Lines.WriteRune('=')
	b64Lines.WriteString(base64.StdEncoding.EncodeToString(crc24[:]))
	b64Lines.WriteRune('\n')

	return fmt.Sprintf("-----BEGIN PGP SIGNATURE-----\n \n%s -----END PGP SIGNATURE-----", b64Lines.String())
}

/*
=== (wenonah)

tree 8782cf2f5894e832865861175f746202e06e1248
parent 348a1ddf790722697ec082e3b500fb12d887fb20
author ljpprojects <owner@ljpprojects.org> +1798496689 1100
committer ljpprojects <owner@ljpprojects.org> +1798496689 1100
gpgsig -----BEGIN PGP SIGNATURE-----

 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazLhsRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAemMAD/W10NORg0K6EBgkpX0lHM
 3MvWtBK5ySIW1ACDCcKZhBoA/ijG0U8hn8xenw1/HzEoeE4+o/da+BvjfNjP3yVu
 zf0B
 =xPD0
 -----END PGP SIGNATURE-----

initialester commit

initialester commit

=== (git)

tree 8782cf2f5894e832865861175f746202e06e1248
parent 348a1ddf790722697ec082e3b500fb12d887fb20
author ljpprojects <owner@ljpprojects.org> 1798496689 +1100
committer ljpprojects <owner@ljpprojects.org> 1798496689 +1100
gpgsig -----BEGIN PGP SIGNATURE-----

 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazLhsRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAemMAD/W10NORg0K6EBgkpX0lHM
 3MvWtBK5ySIW1ACDCcKZhBoA/ijG0U8hn8xenw1/HzEoeE4+o/da+BvjfNjP3yVu
 zf0B
 =xPD0
 -----END PGP SIGNATURE-----

initialester commit
*/

func (CommitObject) objectMarker()                 {}
func (CommitObject) ObjectKind() ObjKind           { return CommitObjKind }
func (CommitObject) NoncompressibleHeader() []byte { return []byte{} }
func (c CommitObject) CompressibleBody() []byte {
	data := make([]byte, 0)
	data = fmt.Appendf(data, "tree %s\n", c.Tree.HexString())
	for _, id := range c.Parents {
		data = fmt.Appendf(data, "parent %s\n", id.HexString())
	}
	data = fmt.Appendf(data, "author %s\n", c.Author.ToString())
	data = fmt.Appendf(data, "committer %s\n", c.Committer.ToString())
	if len(c.GpgSig) > 0 {
		data = fmt.Appendf(data, "gpgsig %s\n", GpgSigToAsciiArmor(c.GpgSig, c.GpgSigCrc))
	}

	data = append(data, '\n')
	data = append(data, c.Message...)

	return data
}

/*
tree 8782cf2f5894e832865861175f746202e06e1248
parent 348a1ddf790722697ec082e3b500fb12d887fb20
author ljpprojects <owner@ljpprojects.org> 1798496689 1100
committer ljpprojects <owner@ljpprojects.org> 1798496689 1100
gpgsig -----BEGIN PGP SIGNATURE-----

 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazLhsRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAemMAD/W10NORg0K6EBgkpX0lHM
 3MvWtBK5ySIW1ACDCcKZhBoA/ijG0U8hn8xenw1/HzEoeE4+o/da+BvjfNjP3yVu
 zf0B
 =xPD0
 -----END PGP SIGNATURE-----
*/

/*
tree 8782cf2f5894e832865861175f746202e06e1248
parent 348a1ddf790722697ec082e3b500fb12d887fb20
author ljpprojects <owner@ljpprojects.org> 1798496689 +1100
committer ljpprojects <owner@ljpprojects.org> 1798496689 +1100
gpgsig -----BEGIN PGP SIGNATURE-----

 iJEEABYKADkWIQSmbRJrV6xvqvefgPoKQzdQIHK0BwUCazLhsRsUgAAAAAAEAA5t
 YW51MiwyLjUrMS4xMiwwLDMACgkQCkM3UCBytAemMAD/W10NORg0K6EBgkpX0lHM
 3MvWtBK5ySIW1ACDCcKZhBoA/ijG0U8hn8xenw1/HzEoeE4+o/da+BvjfNjP3yVu
 zf0B
 =xPD0
 -----END PGP SIGNATURE-----
*/

func readPgpSigValue(s string) ([]byte, [3]byte, uint, error) {
	read := uint(0)

	// We expect 5 dashes
	for i := 0; i < 5; i++ {
		read++
		if s[read-1] != '-' {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '-', got '%c'", s[read-1])
		}
	}

	// Then we expect 'BEGIN PGP SIGNATURE'
	seq := "BEGIN PGP SIGNATURE"
	for i := uint(0); i < uint(len(seq)); i++ {
		read++
		if s[read-1] != seq[i] {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '%c', got '%c'", seq[i], s[read-1])
		}
	}

	// And 5 more dashes
	for i := 0; i < 5; i++ {
		read++
		if s[read-1] != '-' {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '-', got '%c'", s[read-1])
		}
	}

	// Then, consume base64 characters, skipping whitespace
	b64 := strings.Builder{}
	prevLF := false
	hasCrc24 := false
	for {
		read++
		r := rune(s[read-1])
		if r == '\n' {
			prevLF = true
			continue
		} else if unicode.IsSpace(r) {
			continue
		} else if r > unicode.MaxASCII {
			return []byte{}, [3]byte{}, read, errors.New("this is not ascii-armored")
		} else if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '+' && r != '/' && r != '=' {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected base64 digit, got %c", r)
		} else if r == '-' {
			read--
			break
		} else if prevLF && r == '=' {
			hasCrc24 = true
			break
		}

		b64.WriteRune(r)
		prevLF = false
	}

	crc24 := [3]byte{}
	if hasCrc24 {
		// Next 4 characters are the base64 of crc24
		b64 := s[read : read+4]
		_, err := base64.StdEncoding.Decode(crc24[:], []byte(b64))
		if err != nil {
			return []byte{}, [3]byte{}, read, err
		}

		read += 4

		for s[read] == '\n' {
			read++
		} // Skip newline/s
	}

	read++ // Skip space

	// Expect 5 dashes
	for i := 0; i < 5; i++ {
		read++
		if s[read-1] != '-' {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '-', got '%c'", s[read-1])
		}
	}

	// Then we expect 'END PGP SIGNATURE'
	seq = "END PGP SIGNATURE"
	for i := uint(0); i < uint(len(seq)); i++ {
		read++
		if s[read-1] != seq[i] {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '%c', got '%c'", seq[i], s[read-1])
		}
	}

	// And 5 more dashes
	for i := 0; i < 5; i++ {
		read++
		if s[read-1] != '-' {
			return []byte{}, [3]byte{}, read, fmt.Errorf("expected '-', got '%c'", s[read-1])
		}
	}

	b, err := base64.StdEncoding.DecodeString(b64.String())
	return b, crc24, read, err
}

func CommitObjFromString(s string, isSha1 bool) (CommitObject, uint, error) {
	read := uint(0)

	var parents []ObjectId
	var tree ObjectId
	var author Signature
	var committer Signature
	var gpgSig []byte
	var gpgSigCrc [3]byte

	for {
		if s[read] == '\n' && s[read+1] == '\n' {
			read += 2
			break
		} else if s[read] == '\n' {
			read++
			continue
		}

		key, r := readKey(s[read:])
		read += r

		if key == "gpgsig" {
			sig, crc, r, err := readPgpSigValue(s[read:])
			read += r
			if err != nil {
				return CommitObject{}, read, err
			}

			gpgSig = sig
			gpgSigCrc = crc
			continue
		}

		val, r := readValue(s[read:])
		read += r

		fmt.Printf("\t\t{{ KEY: %s }}\n", key)

		if key == "tree" {
			t, err := ObjectIdFromHexString(val, isSha1)
			tree = t
			if err != nil {
				return CommitObject{}, read, err
			}
		} else if key == "author" {
			sig, err := SignatureFromString(val)
			author = sig
			if err != nil {
				return CommitObject{}, read, err
			}
		} else if key == "committer" {
			sig, err := SignatureFromString(val)
			committer = sig
			if err != nil {
				return CommitObject{}, read, err
			}
		} else if key == "parent" {
			id, err := ObjectIdFromHexString(val, isSha1)
			parents = append(parents, id)
			if err != nil {
				return CommitObject{}, read, err
			}
		}
	}

	// read now points to after the newline, so the rest of data is commit message
	message := s[read:]

	return CommitObject{
		Parents:   parents,
		Tree:      tree,
		Author:    author,
		Committer: committer,
		Message:   message,
		GpgSig:    gpgSig,
		GpgSigCrc: gpgSigCrc,
	}, read, nil
}

func CommitObjFromBytes(data []byte, isSha1 bool) (CommitObject, uint, error) {
	read := uint(0)

	csReader := countingReader{r: bytes.NewReader(data)}
	zlibReader, err := zlib.NewReader(&csReader)
	if err != nil {
		return CommitObject{}, read, err
	}
	defer zlibReader.Close()

	dcBytes, err := io.ReadAll(zlibReader)
	read += csReader.read
	if err != nil {
		return CommitObject{}, read, err
	}

	obj, _, err := CommitObjFromString(string(dcBytes), isSha1)
	return obj, read, err
}
