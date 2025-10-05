package plan

import "testing"

func TestCreateOrder(t *testing.T) {
	t.Run("valid order", func(t *testing.T) {
		order, err := OrderElements(
			Simple("A", "B", "C"),
			Simple("B", "C"),
			Simple("C", "D"),
			Simple("D"),
		)

		if err != nil {
			t.Error(err)
			return
		}

		for idx, e := range []string{
			"D",
			"C",
			"B",
			"A",
		} {
			if order[idx].Name() != e {
				t.Error("failed to create proper order")
			}
		}
	})

	t.Run("cyclic dependency", func(t *testing.T) {
		_, err := OrderElements(
			Simple("A", "B"),
			Simple("B", "C"),
			Simple("C", "A"),
		)

		if err == nil {
			t.Error("failed to detect cyclic dependency")
		}

		_, err = OrderElements(
			Simple("A"),
		)

		if err != nil {
			t.Error("detected cyclic dependency where there is none")
		}
	})

	t.Run("nested cycling dependency", func(t *testing.T) {
		_, err := OrderElements(
			Simple("A", "B"),
			Simple("B", "C"),
			Simple("C", "D"),
			Simple("D", "B"),
		)

		if err == nil {
			t.Error("failed to detect cyclic dependency")
		}

		_, err = OrderElements(
			Simple("A", "C"),
			Simple("C", "B"),
			Simple("B", "D"),
			Simple("D", "A"),
		)

		if err == nil {
			t.Error("failed to detect cyclic dependency")
		}
	})
}
