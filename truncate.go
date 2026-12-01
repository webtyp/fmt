package fmt

// Using shared constants from mapping.go for consistency

// validateIntParam validates and converts any numeric type to int
// Universal method that follows buffer API architecture - eliminates code duplication
func (c *Conv) validateIntParam(param any, allowZero bool) (int, bool) {
	var val int
	var ok bool
	switch v := param.(type) {
	case int, int8, int16, int32, int64:
		// Use type assertion to handle all integer types
		if i, isInt := param.(int); isInt {
			val, ok = i, true
		} else if i8, isInt8 := param.(int8); isInt8 {
			val, ok = int(i8), true
		} else if i16, isInt16 := param.(int16); isInt16 {
			val, ok = int(i16), true
		} else if i32, isInt32 := param.(int32); isInt32 {
			val, ok = int(i32), true
		} else if i64, isInt64 := param.(int64); isInt64 {
			val, ok = int(i64), true
		}
	case uint, uint8, uint16, uint32, uint64:
		if u, isUint := param.(uint); isUint {
			val, ok = int(u), true
		} else if u8, isUint8 := param.(uint8); isUint8 {
			val, ok = int(u8), true
		} else if u16, isUint16 := param.(uint16); isUint16 {
			val, ok = int(u16), true
		} else if u32, isUint32 := param.(uint32); isUint32 {
			val, ok = int(u32), true
		} else if u64, isUint64 := param.(uint64); isUint64 {
			val, ok = int(u64), true
		}
	case float32:
		val, ok = int(v), true
	case float64:
		val, ok = int(v), true
	default:
		val, ok = 0, false
	}

	if !ok {
		return 0, false
	}
	// Unified validation logic
	if allowZero {
		return val, val >= 0
	}
	return val, val > 0
}

// utf8RuneCount counts UTF-8 code points in b without stdlib imports.
func utf8RuneCount(b []byte) int {
	n := 0
	for _, c := range b {
		if c&0xC0 != 0x80 {
			n++
		}
	}
	return n
}

// utf8PrefixRunes returns the byte prefix of s containing at most maxRunes UTF-8 code points,
// never splitting a multi-byte sequence.
func utf8PrefixRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := 0
	for i := 0; i < len(s); i++ {
		if s[i]&0xC0 != 0x80 {
			if runes == maxRunes {
				return s[:i]
			}
			runes++
		}
	}
	return s
}

// truncateWithEllipsis helper method to reduce code duplication
// Handles the common pattern of truncating content and adding ellipsis
func (c *Conv) truncateWithEllipsis(content string, maxWidth int) {
	ellipsisLen := len(ellipsisStr)
	if maxWidth >= ellipsisLen {
		keep := max(maxWidth-ellipsisLen, 0)
		c.ResetBuffer(BuffOut)
		c.WrString(BuffOut, utf8PrefixRunes(content, keep))
		c.WrString(BuffOut, ellipsisStr)
	} else {
		c.ResetBuffer(BuffOut)
		c.WrString(BuffOut, utf8PrefixRunes(content, maxWidth))
	}
}

// Truncate truncates a Conv so that it does not exceed the specified width.
// If the Conv is longer, it truncates it and adds "..." if there is space.
// If the Conv is shorter or equal to the width, it remains unchanged.
// The reservedChars parameter indicates how many characters should be reserved for suffixes.
// This parameter is optional - if not provided, no characters are reserved (equivalent to passing 0).
// eg: Convert("Hello, World!").Truncate(10) => "Hello, ..."
// eg: Convert("Hello, World!").Truncate(10, 3) => "Hell..."
// eg: Convert("Hello").Truncate(10) => "Hello"
func (t *Conv) Truncate(maxWidth any, reservedChars ...any) *Conv {
	if t.hasContent(BuffErr) {
		return t // Error chain interruption
	}

	// OPTIMIZED: Direct buffer processing
	if t.outLen == 0 {
		return t
	}

	// Validate maxWidth parameter
	mWI, ok := t.validateIntParam(maxWidth, false)
	if !ok {
		return t
	}

	// Count UTF-8 runes so multi-byte characters (accents, CJK, emoji) are never split.
	if utf8RuneCount(t.out[:t.outLen]) > mWI {
		// Get reserved chars value
		rCI := 0
		if len(reservedChars) > 0 {
			if val, ok := t.validateIntParam(reservedChars[0], true); ok {
				rCI = val
			}
		}
		// Ensure rCI does not exceed mWI
		if rCI > mWI {
			rCI = mWI
		} // Calculate the width available for the Conv itself, excluding reserved chars
		eW := max(mWI-rCI, 0)
		ellipsisLen := len(ellipsisStr)
		if rCI > 0 && mWI >= ellipsisLen && eW >= ellipsisLen {
			Conv := t.GetString(BuffOut)
			t.truncateWithEllipsis(Conv, eW)
		} else if rCI == 0 && mWI >= ellipsisLen {
			Conv := t.GetString(BuffOut)
			t.truncateWithEllipsis(Conv, mWI)
		} else {
			Conv := t.GetString(BuffOut)
			t.ResetBuffer(BuffOut)
			t.WrString(BuffOut, utf8PrefixRunes(Conv, mWI))
		}
	}

	return t
}
