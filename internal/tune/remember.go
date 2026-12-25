package tune

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// oneRun is a line of the file of runs.
type oneRun struct {
	Setting Setting `json:"rules,omitempty"`
	Village
	Run
}

// Remember keeps every run in a file from now on, and knows the runs that are in
// it already. A search makes the same choices again from the same runs, so one
// that was stopped goes on where it was. what says which search the file is of:
// the runs of another one are refused.
func (l *Lab) Remember(path, what string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	head, _ := json.Marshal(what)
	in, good := bufio.NewReader(f), int64(0)
	for n := 0; ; n++ {
		line, err := in.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			break // and half a line, of a run that was being written, is forgotten
		}
		if err != nil {
			f.Close()
			return err
		}
		line = bytes.TrimSpace(line)
		var r oneRun
		if n == 0 && !bytes.Equal(line, head) {
			f.Close()
			return fmt.Errorf("%s is of another search: other targets, rules, seeds or runs, or another version of the game. Name another place, or remove it", path)
		} else if n > 0 {
			if err := json.Unmarshal(line, &r); err != nil {
				f.Close()
				return fmt.Errorf("%s, line %d: %v", path, n+1, err)
			}
			l.known[runKey(r.Setting, r.Village)] = r.Run
		}
		good += int64(len(line)) + 1
	}
	if err := f.Truncate(good); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Seek(good, io.SeekStart); err != nil {
		f.Close()
		return err
	}
	if good == 0 {
		if _, err := f.Write(append(head, '\n')); err != nil {
			f.Close()
			return err
		}
	}
	l.keep = func(s Setting, v Village, r Run) error {
		line, err := json.Marshal(oneRun{s, v, r})
		if err == nil {
			_, err = f.Write(append(line, '\n'))
		}
		return err
	}
	l.close = f.Close
	return nil
}

// Close ends Remember.
func (l *Lab) Close() error {
	if l.close == nil {
		return nil
	}
	defer func() { l.keep, l.close = nil, nil }()
	return l.close()
}
