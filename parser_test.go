// Copyright 2025 Joshua Rich <joshua.rich@gmail.com>.
// SPDX-License-Identifier: 	MIT

package feeds_test

import (
	"bytes"
	"os"
	"testing"

	feeds "github.com/immanent-tech/go-syndication"
	"github.com/immanent-tech/go-syndication/atom"
	"github.com/immanent-tech/go-syndication/rdf"
	"github.com/immanent-tech/go-syndication/rss"
	"github.com/immanent-tech/go-syndication/types"
	"github.com/immanent-tech/go-syndication/validation"
	"github.com/stretchr/testify/require"
)

func TestDecodeRSS(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		file      string
		wantErr   bool
	}{
		{
			name: "valid rss",
			file: "test/feedvalidator/testcases/rss/must/rss20_spec_sample_noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.Decode[*rss.RSS](tt.namespace, rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Decode() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Decode() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestDecodeAtom(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		file      string
		wantErr   bool
	}{
		{
			name: "valid rss",
			file: "test/feedvalidator/testcases/atom/1.1/brief-noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.Decode[*atom.Feed](tt.namespace, rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Decode() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Decode() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestDecodeRDF(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		file      string
		wantErr   bool
	}{
		{
			name: "valid rdf",
			file: "test/feedvalidator/testcases/rss/must/rss10_spec_sample_noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.Decode[*rdf.RDF](tt.namespace, rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Decode() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Decode() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestNewDecoderRSS(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{
			name: "rss",
			file: "test/feedvalidator/testcases/rss/must/rss20_spec_sample_noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.NewDecoder[*rss.RSS](rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("NewDecoder() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("NewDecoder() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestNewDecoderAtom(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{
			name: "atom",
			file: "test/feedvalidator/testcases/atom/1.1/brief-noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.NewDecoder[*atom.Feed](rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("NewDecoder() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("NewDecoder() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestNewDecoderRDF(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr bool
	}{
		{
			name: "rdf",
			file: "test/feedvalidator/testcases/rss/must/rss10_spec_sample_noerror.xml",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.NewDecoder[*rdf.RDF](rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("NewDecoder() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("NewDecoder() succeeded unexpectedly")
			}
			require.Nil(t, validation.ValidateStruct(got))
		})
	}
}

func TestDetectSourceType(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		want    types.Source
		wantErr bool
	}{
		{
			name: "rss",
			file: "test/feedvalidator/testcases/rss/must/rss20_spec_sample_noerror.xml",
			want: types.SourceRSS,
		},
		{
			name: "atom",
			file: "test/feedvalidator/testcases/atom/1.1/brief-noerror.xml",
			want: types.SourceAtom,
		},
		{
			name: "rdf",
			file: "test/feedvalidator/testcases/rss/must/rss10_spec_sample_noerror.xml",
			want: types.SourceRDF,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := os.ReadFile(tt.file)
			require.NoError(t, err)
			rd := bytes.NewReader(data)

			got, gotErr := feeds.DetectSourceType(rd)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("DetectSourceType() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("DetectSourceType() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("DetectSourceType() = %v, want %v", got, tt.want)
			}
		})
	}
}
