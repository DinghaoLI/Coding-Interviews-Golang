package problem004

import (
	"testing"
	"github.com/stretchr/testify/assert"
)

type para struct {
	str []byte
	length int
}

type ans struct {
	res []byte
}

type question struct {
	p para
	a ans
}

func Test_OK(t *testing.T) {
	ast := assert.New(t)

	qs := []question{
		question{
			p: para{
				str: []byte{'a',' ','b',' ','c','x','x','x','x'},
				length: 5,
			},
			a: ans{
				res: []byte{'a','%','2','0','b','%','2','0','c'},
			},
		},
	}

	for _, q := range qs {
		a, p := q.a, q.p
		replaceSpace(p.str, p.length)
		ast.Equal(string(a.res), string(p.str), "输入:%v", p)
	}
}

func TestReplaceSpaceSpareCapacity(t *testing.T) {
	buf := make([]byte, 16, 32)
	copy(buf, "We Are Happy!!!!")
	got := replaceSpace(buf, len(buf))
	assert.Equal(t, "We%20Are%20Happy!!!!", string(got))
	assert.True(t, &buf[0] == &got[0])
}

func TestReplaceSpaceGrow(t *testing.T) {
	buf := []byte{' ', 'a', ' '}
	assert.Equal(t, "%20a%20", string(replaceSpace(buf, len(buf))))
}
