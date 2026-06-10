package protoenum_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/apstndb/protoenum"
)

// descriptorpb enums cover both conventions without extra dependencies:
// FieldDescriptorProto_Type values carry the "TYPE_" prefix;
// FileOptions_OptimizeMode values (SPEED, CODE_SIZE, LITE_RUNTIME) do not.

func TestFormat(t *testing.T) {
	t.Parallel()

	if got := protoenum.Format(descriptorpb.FieldDescriptorProto_TYPE_STRING); got != "STRING" {
		t.Errorf("Format(TYPE_STRING) = %q, want %q", got, "STRING")
	}
	if got := protoenum.Format(descriptorpb.FileOptions_CODE_SIZE); got != "CODE_SIZE" {
		t.Errorf("Format(CODE_SIZE) = %q, want %q", got, "CODE_SIZE")
	}
	if got := protoenum.Format(descriptorpb.FieldDescriptorProto_Type(9999)); got != "9999" {
		t.Errorf("Format(unknown) = %q, want %q", got, "9999")
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		in   string
		want descriptorpb.FieldDescriptorProto_Type
	}{
		{"STRING", descriptorpb.FieldDescriptorProto_TYPE_STRING},
		{"string", descriptorpb.FieldDescriptorProto_TYPE_STRING},
		{"TYPE_STRING", descriptorpb.FieldDescriptorProto_TYPE_STRING},
		{"type_string", descriptorpb.FieldDescriptorProto_TYPE_STRING},
		{"INT64", descriptorpb.FieldDescriptorProto_TYPE_INT64},
	} {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			got, err := protoenum.Parse[descriptorpb.FieldDescriptorProto_Type](tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}

	t.Run("unprefixed enum", func(t *testing.T) {
		t.Parallel()
		got, err := protoenum.Parse[descriptorpb.FileOptions_OptimizeMode]("lite_runtime")
		if err != nil {
			t.Fatal(err)
		}
		if got != descriptorpb.FileOptions_LITE_RUNTIME {
			t.Errorf("Parse(lite_runtime) = %v, want LITE_RUNTIME", got)
		}
	})

	t.Run("unknown name", func(t *testing.T) {
		t.Parallel()
		if _, err := protoenum.Parse[descriptorpb.FileOptions_OptimizeMode]("TURBO"); err == nil {
			t.Error("Parse(TURBO): want error, got nil")
		}
	})
}

func TestNames(t *testing.T) {
	t.Parallel()

	got := protoenum.Names[descriptorpb.FileOptions_OptimizeMode]()
	want := []string{"SPEED", "CODE_SIZE", "LITE_RUNTIME"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Names mismatch (-want +got):\n%s", diff)
	}

	// Prefixed enums list trimmed names.
	typeNames := protoenum.Names[descriptorpb.FieldDescriptorProto_Type]()
	if len(typeNames) == 0 || typeNames[0] != "DOUBLE" {
		t.Errorf("Names[FieldDescriptorProto_Type][0] = %v, want DOUBLE", typeNames)
	}
}
