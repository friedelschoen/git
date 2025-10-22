package object

import (
	"bufio"
	"fmt"
	"log"
	"strings"
)

type Commit struct {
	Object
	Parents   []OID
	Tree      OID
	Author    Signature
	Committer Signature
}

func (obj *Object) AsCommit() (*Commit, error) {
	if obj.Type != ObjectCommit {
		return nil, ErrObjectType
	}
	commit := &Commit{
		Object: *obj,
	}
	scan := bufio.NewScanner(obj)
	for scan.Scan() {
		if len(scan.Bytes()) == 0 {
			/* skip empty line */
			scan.Scan()
			break
		}
		key, value, _ := strings.Cut(scan.Text(), " ")
		switch key {
		case "commit":
			if string(obj.ID) != value {
				return nil, fmt.Errorf("invalid field `commit`: expected %s, got %s", obj.ID, value)
			}
		case "tree":
			commit.Tree = OID(value)
		case "parent":
			commit.Parents = append(commit.Parents, OID(value))
		case "author":
			var err error
			commit.Author, err = parseSignature(value)
			if err != nil {
				return nil, err
			}
		case "committer":
			var err error
			commit.Committer, err = parseSignature(value)
			if err != nil {
				return nil, err
			}
		default:
			log.Printf("warn: invalid key `%s` in commit", key)
		}
	}

	return commit, scan.Err()
}
