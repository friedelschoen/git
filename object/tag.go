package object

import (
	"bufio"
	"log"
	"strings"
)

type Tag struct {
	Object
	Target OID
	Type   string
	Tag    string
	Tagger Signature
}

func (obj *Object) AsTag() (*Tag, error) {
	if obj.Type != ObjectTag {
		return nil, ErrObjectType
	}
	tag := &Tag{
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
		case "object":
			tag.Target = OID(value)
		case "type":
			tag.Type = value
		case "tag":
			tag.Tag = value
		case "tagger":
			var err error
			tag.Tagger, err = parseSignature(value)
			if err != nil {
				return nil, err
			}
		default:
			log.Printf("warn: invalid key `%s` in tag", key)
		}
	}

	return tag, scan.Err()
}
