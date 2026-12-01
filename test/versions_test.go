package goutil_test

import (
	"testing"

	"github.com/mikeschinkel/go-goutil"
)

func TestUnifyFindings(t *testing.T) {
	tests := []struct {
		name     string
		findings []goutil.FindingType
		want     goutil.FindingType
	}{
		{
			name:     "no findings returns NoChanges",
			findings: nil,
			want:     goutil.FindingNoChanges,
		},
		{
			name:     "single Breaking returns Breaking",
			findings: []goutil.FindingType{goutil.FindingBreaking},
			want:     goutil.FindingBreaking,
		},
		{
			name:     "single Unknown returns Unknown",
			findings: []goutil.FindingType{goutil.FindingUnknown},
			want:     goutil.FindingUnknown,
		},
		{
			name:     "single LikelyCompatible returns LikelyCompatible",
			findings: []goutil.FindingType{goutil.FindingLikelyCompatible},
			want:     goutil.FindingLikelyCompatible,
		},
		{
			name:     "single MaybeCompatible returns MaybeCompatible",
			findings: []goutil.FindingType{goutil.FindingMaybeCompatible},
			want:     goutil.FindingMaybeCompatible,
		},
		{
			name:     "single NoChanges returns NoChanges",
			findings: []goutil.FindingType{goutil.FindingNoChanges},
			want:     goutil.FindingNoChanges,
		},
		{
			name:     "single Unspecified returns NoChanges",
			findings: []goutil.FindingType{goutil.FindingUnspecified},
			want:     goutil.FindingNoChanges,
		},
		// Breaking wins over everything
		{
			name: "Breaking wins over Unknown",
			findings: []goutil.FindingType{
				goutil.FindingUnknown,
				goutil.FindingBreaking,
			},
			want: goutil.FindingBreaking,
		},
		{
			name: "Breaking wins over LikelyCompatible",
			findings: []goutil.FindingType{
				goutil.FindingLikelyCompatible,
				goutil.FindingBreaking,
			},
			want: goutil.FindingBreaking,
		},
		{
			name: "Breaking first short-circuits",
			findings: []goutil.FindingType{
				goutil.FindingBreaking,
				goutil.FindingLikelyCompatible,
				goutil.FindingUnknown,
			},
			want: goutil.FindingBreaking,
		},
		// Unknown wins over MaybeCompatible and LikelyCompatible
		{
			name: "Unknown wins over LikelyCompatible",
			findings: []goutil.FindingType{
				goutil.FindingLikelyCompatible,
				goutil.FindingUnknown,
			},
			want: goutil.FindingUnknown,
		},
		{
			name: "Unknown wins over MaybeCompatible",
			findings: []goutil.FindingType{
				goutil.FindingMaybeCompatible,
				goutil.FindingUnknown,
			},
			want: goutil.FindingUnknown,
		},
		// MaybeCompatible wins over LikelyCompatible
		{
			name: "MaybeCompatible wins over LikelyCompatible",
			findings: []goutil.FindingType{
				goutil.FindingLikelyCompatible,
				goutil.FindingMaybeCompatible,
			},
			want: goutil.FindingMaybeCompatible,
		},
		{
			name: "MaybeCompatible wins over LikelyCompatible reversed",
			findings: []goutil.FindingType{
				goutil.FindingMaybeCompatible,
				goutil.FindingLikelyCompatible,
			},
			want: goutil.FindingMaybeCompatible,
		},
		// LikelyCompatible wins over NoChanges
		{
			name: "LikelyCompatible wins over NoChanges",
			findings: []goutil.FindingType{
				goutil.FindingNoChanges,
				goutil.FindingLikelyCompatible,
			},
			want: goutil.FindingLikelyCompatible,
		},
		// NoChanges and Unspecified are neutral
		{
			name: "NoChanges and Unspecified produce NoChanges",
			findings: []goutil.FindingType{
				goutil.FindingNoChanges,
				goutil.FindingUnspecified,
			},
			want: goutil.FindingNoChanges,
		},
		// LikelyCompatible does not override MaybeCompatible
		{
			name: "LikelyCompatible does not override MaybeCompatible",
			findings: []goutil.FindingType{
				goutil.FindingMaybeCompatible,
				goutil.FindingLikelyCompatible,
				goutil.FindingNoChanges,
			},
			want: goutil.FindingMaybeCompatible,
		},
		// UserReviewedNonBreaking
		{
			name:     "single UserReviewedNonBreaking returns itself",
			findings: []goutil.FindingType{goutil.FindingUserReviewedNonBreaking},
			want:     goutil.FindingUserReviewedNonBreaking,
		},
		{
			name: "UserReviewedNonBreaking wins over NoChanges",
			findings: []goutil.FindingType{
				goutil.FindingNoChanges,
				goutil.FindingUserReviewedNonBreaking,
			},
			want: goutil.FindingUserReviewedNonBreaking,
		},
		{
			name: "MaybeCompatible wins over UserReviewedNonBreaking",
			findings: []goutil.FindingType{
				goutil.FindingUserReviewedNonBreaking,
				goutil.FindingMaybeCompatible,
			},
			want: goutil.FindingMaybeCompatible,
		},
		{
			name: "Breaking wins over UserReviewedNonBreaking",
			findings: []goutil.FindingType{
				goutil.FindingUserReviewedNonBreaking,
				goutil.FindingBreaking,
			},
			want: goutil.FindingBreaking,
		},
		// Full priority chain
		{
			name: "full priority chain without Breaking",
			findings: []goutil.FindingType{
				goutil.FindingNoChanges,
				goutil.FindingLikelyCompatible,
				goutil.FindingMaybeCompatible,
				goutil.FindingUnknown,
			},
			want: goutil.FindingUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutil.UnifyFindings(tt.findings...)
			if got != tt.want {
				t.Errorf("UnifyFindings(%v) = %q, want %q", tt.findings, got, tt.want)
			}
		})
	}
}

func TestSuggestNextVersions(t *testing.T) {
	tests := []struct {
		name       string
		latestTag  string
		breaking   bool
		wantCompat string
		wantBreak  string
		wantErr    bool
	}{
		{
			name:       "patch bump for compatible v1.x",
			latestTag:  "v1.2.3",
			breaking:   false,
			wantCompat: "v1.2.4",
			wantBreak:  "v2.0.0",
		},
		{
			name:       "major bump for breaking v1.x",
			latestTag:  "v1.2.3",
			breaking:   true,
			wantCompat: "",
			wantBreak:  "v2.0.0",
		},
		{
			name:       "patch bump for compatible v0.x",
			latestTag:  "v0.5.0",
			breaking:   false,
			wantCompat: "v0.5.1",
			wantBreak:  "v0.6.0",
		},
		{
			name:       "minor bump for breaking v0.x",
			latestTag:  "v0.5.0",
			breaking:   true,
			wantCompat: "",
			wantBreak:  "v0.6.0",
		},
		{
			name:       "v0.0.x compatible bump",
			latestTag:  "v0.0.1",
			breaking:   false,
			wantCompat: "v0.0.2",
			wantBreak:  "v0.1.0",
		},
		{
			name:      "invalid tag returns error",
			latestTag: "not-semver",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := goutil.SuggestNextVersions(tt.latestTag, tt.breaking)
			if tt.wantErr {
				if err == nil {
					t.Errorf("SuggestNextVersions(%q, %v) expected error, got nil", tt.latestTag, tt.breaking)
				}
				return
			}
			if err != nil {
				t.Errorf("SuggestNextVersions(%q, %v) unexpected error: %v", tt.latestTag, tt.breaking, err)
				return
			}
			if got.Compatible != tt.wantCompat {
				t.Errorf("SuggestNextVersions(%q, %v).Compatible = %q, want %q",
					tt.latestTag, tt.breaking, got.Compatible, tt.wantCompat)
			}
			if got.Breaking != tt.wantBreak {
				t.Errorf("SuggestNextVersions(%q, %v).Breaking = %q, want %q",
					tt.latestTag, tt.breaking, got.Breaking, tt.wantBreak)
			}
		})
	}
}
