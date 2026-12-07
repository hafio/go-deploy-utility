package systemd

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/hafio/go-deploy-utility/charset"
)

// maxUnit is the longest unit name systemd accepts, in bytes.
const maxUnit = 255

// ValidUnit refuses a unit name the Client will not hand to systemctl: empty, longer
// than 255 bytes, starting with '-' (which systemctl would read as an option), or
// holding a control character or whitespace. Nothing else is judged, because a unit name
// may carry '@', ':' and '\' (an escaped path). The error names the rule and the offset,
// never the value.
func ValidUnit(unit string) error {
	switch {
	case unit == "":
		return errors.New("the unit name is empty; name the unit, such as app.service")
	case len(unit) > maxUnit:
		return fmt.Errorf("the unit name is %d bytes long, over systemd's limit of %d; use a shorter name",
			len(unit), maxUnit)
	case unit[0] == '-':
		return errors.New("the unit name starts with '-', which systemctl would read as an option; " +
			"name the unit, such as app.service")
	}
	if j := strings.IndexFunc(unit, charset.IsControl); j >= 0 {
		c, _ := utf8.DecodeRuneInString(unit[j:])
		return fmt.Errorf("the unit name contains a control character (0x%02x) at offset %d", c, j)
	}
	if j := strings.IndexFunc(unit, charset.IsSpace); j >= 0 {
		return fmt.Errorf("the unit name contains whitespace at offset %d; a unit name is one word", j)
	}
	return nil
}

// ValidProperty refuses a property name that is empty or holds anything but ASCII letters
// and digits, which is every name `systemctl show -p` takes. The error names the offset,
// never the value.
func ValidProperty(p string) error {
	if p == "" {
		return errors.New("the property name is empty; name one, such as NRestarts")
	}
	for i := 0; i < len(p); i++ {
		switch c := p[i]; {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		default:
			return fmt.Errorf("the property name has a character outside A-Z, a-z and 0-9 at offset %d; "+
				"name one, such as NRestarts", i)
		}
	}
	return nil
}
