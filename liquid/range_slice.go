package liquid

import "iter"

// RangeSlice is a from/to selection of an integer range, iterated without building it.
type RangeSlice struct {
	first          int
	length         int
	direction      int
	resourceLimits *ResourceLimits
}

// NewRangeSlice selects the items of r at indexes [from, to); a nil to means to the end.
func NewRangeSlice(r *Range, from int, to *int, resourceLimits *ResourceLimits) *RangeSlice {
	rangeLength := max(r.End-r.Start+1, 0)
	start := max(from, 0)
	finish := rangeLength
	if to != nil {
		finish = min(*to, rangeLength)
	}
	return &RangeSlice{
		first:          r.Start + start,
		length:         max(finish-start, 0),
		direction:      1,
		resourceLimits: resourceLimits,
	}
}

// Len returns the number of selected items.
func (s *RangeSlice) Len() int {
	return s.length
}

// Reverse makes iteration run from the last selected item to the first.
func (s *RangeSlice) Reverse() {
	if s.length > 0 {
		s.first += s.direction * (s.length - 1)
		s.direction = -s.direction
	}
}

// All yields each selected item, adding one render score point per item.
func (s *RangeSlice) All() iter.Seq[interface{}] {
	return func(yield func(interface{}) bool) {
		value := s.first
		for range s.length {
			if s.resourceLimits != nil {
				s.resourceLimits.IncrementRenderScore(1)
			}
			if !yield(value) {
				return
			}
			value += s.direction
		}
	}
}
