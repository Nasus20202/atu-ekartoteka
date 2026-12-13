package voting

import (
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
)

func TestVotingDtoConverters(t *testing.T) {
	ends := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	created := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	item := ToListItemDto(ListItemSource{
		ID: "v1", Title: "Budżet", Status: StatusActive, EndsAt: &ends, CreatedAt: created,
		Hoa: HoaRef{ID: "h1", Name: "Wspólnota"}, QuestionCount: 2, BallotCount: 3,
	})
	if item.ID != "v1" || item.Status != StatusActive || item.EndsAt == nil || item.HoaID != "h1" || item.HoaName != "Wspólnota" || item.QuestionCount != 2 || item.BallotCount != 3 {
		t.Errorf("item = %+v", item)
	}
	if got := ToListItemDto(ListItemSource{}); got.EndsAt != nil {
		t.Errorf("empty endsAt = %+v", got.EndsAt)
	}

	description := "Opis"
	dto := ToDto(Source{
		ID: "v1", Title: "Budżet", Description: &description, Status: StatusDraft, EndsAt: &ends,
		AllowAbstain: true, Hoa: HoaRef{ID: "h1", Name: "Wspólnota"},
		Questions: []QuestionDto{{ID: "q1", Position: 0, Text: "Czy?"}},
	})
	if dto.ID != "v1" || dto.Description == nil || *dto.Description != "Opis" || !dto.AllowAbstain || len(dto.Questions) != 1 {
		t.Errorf("dto = %+v", dto)
	}
	if got := ToDto(Source{}); len(got.Questions) != 0 || got.EndsAt != nil {
		t.Errorf("empty dto = %+v", got)
	}
}

func TestVoterAndOwnBallotDto(t *testing.T) {
	owner, address, building := "Jan Kowalski", "Lipowa", "5"
	share := 0.25
	name, email := "Jan", "jan@example.com"
	votes := []Vote{{QuestionID: "q1", Choice: ChoiceFor}, {QuestionID: "q2", Choice: ChoiceAbstain}}

	dto := ToVoterDto(VoterSource{
		ID: "b1", CreatedAt: time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC),
		User:      &VoterAccount{Name: &name, Email: email},
		Apartment: VoterApartment{Owner: &owner, Address: &address, Building: &building, Number: "1", ShareRatio: &share},
		Votes:     votes,
	})
	if dto.BallotID != "b1" || dto.Owner != "Jan Kowalski" || dto.FromMeeting || dto.AccountName == nil || *dto.AccountName != "Jan" || dto.VoterEmail == nil || *dto.VoterEmail != email {
		t.Errorf("voter dto = %+v", dto)
	}
	if dto.Answers["q1"] != ChoiceFor || dto.Answers["q2"] != ChoiceAbstain || dto.Apartment.Number != "1" || dto.Share == nil || *dto.Share != 0.25 {
		t.Errorf("voter dto answers = %+v", dto)
	}

	meeting := ToVoterDto(VoterSource{ID: "b2", Apartment: VoterApartment{Number: "2"}})
	if meeting.Owner != "Brak danych o właścicielu" || !meeting.FromMeeting || meeting.AccountName != nil || meeting.VoterEmail != nil || len(meeting.Answers) != 0 {
		t.Errorf("meeting dto = %+v", meeting)
	}

	own := ToOwnBallotDto(OwnBallotSource{
		ID: "b3", ShareRatio: &share, Votes: votes,
		Apartment: labels.Apartment{Address: &address, Building: &building, Number: "1"},
	})
	if own.ID != "b3" || !own.FromMeeting || own.Apartment != "Lipowa 5/1" || own.Answers["q1"] != ChoiceFor {
		t.Errorf("own dto = %+v", own)
	}
	ownAccount := ToOwnBallotDto(OwnBallotSource{ID: "b4", UserID: strptr("u1")})
	if ownAccount.FromMeeting {
		t.Errorf("account ballot must not be from meeting: %+v", ownAccount)
	}
}

func strptr(value string) *string { return &value }

func TestQuestionResultsAndVoterDtos(t *testing.T) {
	questions := []QuestionDto{{ID: "q1", Text: "Czy?"}, {ID: "q2", Text: "Kiedy?"}}
	results := ToQuestionResults(questions,
		[]VoteCountRow{
			{QuestionID: "q1", Choice: ChoiceFor, Count: 2},
			{QuestionID: "q1", Choice: ChoiceAgainst, Count: 1},
			{QuestionID: "q1", Choice: ChoiceAbstain, Count: 1},
			{QuestionID: "q2", Choice: ChoiceFor, Count: 1},
			{QuestionID: "other", Choice: ChoiceFor, Count: 9},
		},
		[]ShareRow{
			{QuestionID: "q1", Choice: ChoiceFor, Share: 0.6},
			{QuestionID: "q1", Choice: ChoiceAgainst, Share: 0.2},
			{QuestionID: "q1", Choice: ChoiceAbstain, Share: 0.2},
		}, 1.0)
	if len(results) != 2 || results[0].Counts.For != 2 || results[0].Counts.Against != 1 || results[0].Counts.Abstain != 1 {
		t.Fatalf("results = %+v", results)
	}
	if results[0].Shares.For != 0.6 || results[0].Total != 4 || results[0].TotalShare != 1.0 || !results[0].Passed || !results[0].CanStillPass {
		t.Errorf("q1 = %+v", results[0])
	}
	if results[1].Passed || !results[1].CanStillPass {
		t.Errorf("q2 = %+v", results[1])
	}
	if got := ToQuestionResults(nil, nil, nil, 0); len(got) != 0 {
		t.Errorf("empty results = %+v", got)
	}

	owner := "Jan Kowalski"
	meeting := ToMeetingApartmentDto(OwnedApartment{
		ID: "a1", Owner: &owner,
		Apartment: labels.Apartment{Address: strptr("Lipowa"), Building: strptr("5"), Number: "1"},
	})
	if meeting.ID != "a1" || meeting.Label == "" {
		t.Errorf("meeting apartment = %+v", meeting)
	}

	name := "Jan"
	voter := ToEligibleVoterDto(EligibleVoterSource{
		ID: "u1", Name: &name, Email: "jan@example.com",
		Apartments: []EligibleApartment{
			{OwnedApartment: OwnedApartment{ID: "a1"}, HasBallot: true},
			{OwnedApartment: OwnedApartment{ID: "a2"}, HasBallot: true},
		},
	})
	if voter.Name != "Jan" || !voter.HasVoted || len(voter.Apartments) != 2 {
		t.Errorf("voter = %+v", voter)
	}
	pending := ToEligibleVoterDto(EligibleVoterSource{
		ID: "u2", Email: "ola@example.com",
		Apartments: []EligibleApartment{{OwnedApartment: OwnedApartment{ID: "a3"}, HasBallot: false}},
	})
	if pending.Name != "ola@example.com" || pending.HasVoted {
		t.Errorf("pending voter = %+v", pending)
	}
	empty := ToEligibleVoterDto(EligibleVoterSource{ID: "u3", Email: "e@example.com"})
	if !empty.HasVoted || len(empty.Apartments) != 0 {
		t.Errorf("empty voter = %+v", empty)
	}

	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	ends := now.Add(24 * time.Hour)
	open := ToTenantDto(TenantSource{
		ID: "v1", Title: "Budżet", Status: StatusActive, EndsAt: &ends, HoaName: "Wspólnota",
		ApartmentCount: 2, QuestionCount: 1, BallotCount: 1,
	}, now)
	if !open.Open || !open.AwaitingVote || open.VotedApartmentCount != 1 || open.HoaName != "Wspólnota" {
		t.Errorf("open tenant = %+v", open)
	}
	done := ToTenantDto(TenantSource{ID: "v2", Status: StatusActive, ApartmentCount: 1, BallotCount: 1}, now)
	if !done.Open || done.AwaitingVote {
		t.Errorf("done tenant = %+v", done)
	}
	closed := ToTenantDto(TenantSource{ID: "v3", Status: StatusClosed, ApartmentCount: 1}, now)
	if closed.Open || closed.AwaitingVote {
		t.Errorf("closed tenant = %+v", closed)
	}
}
