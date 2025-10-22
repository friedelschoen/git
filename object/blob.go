package object

type Blob struct {
	Object
}

func (obj *Object) AsBlob() (*Blob, error) {
	if obj.Type != ObjectBlob {
		return nil, ErrObjectType
	}

	return &Blob{Object: *obj}, nil
}
