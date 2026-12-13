package voting

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"

	"github.com/stretchr/testify/require"
)

func TestVotingDtoConverters(t *testing.T) {
	t.Parallel()
	ends := time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	created := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	item := ToListItemDto(ListItemSource{
		ID: "v1", Title: "Budżet", Status: StatusActive, EndsAt: &ends, CreatedAt: created,
		Hoa: HoaRef{ID: "h1", Name: "Wspólnota"}, QuestionCount: 2, BallotCount: 3,
	})
	assert.Equal(t, "v1", item.ID, "item = %+v", item)
	assert.Equal(t, StatusActive, item.Status, "item = %+v", item)
	assert.NotNil(t, item.EndsAt, "item = %+v", item)
	assert.Equal(t, "h1", item.HoaID, "item = %+v", item)
	assert.Equal(t, "Wspólnota", item.HoaName, "item = %+v", item)
	assert.Equal(t, 2, item.QuestionCount, "item = %+v", item)
	assert.Equal(t, 3, item.BallotCount, "item = %+v", item)
	got := ToListItemDto(ListItemSource{})
	assert.Nil(t, got.EndsAt, "empty endsAt = %+v", got.EndsAt)

	description := "Opis"
	dto := ToDto(Source{
		ID: "v1", Title: "Budżet", Description: &description, Status: StatusDraft, EndsAt: &ends,
		AllowAbstain: true, Hoa: HoaRef{ID: "h1", Name: "Wspólnota"},
		Questions: []QuestionDto{{ID: "q1", Position: 0, Text: "Czy?"}},
	})
	assert.Equal(t, "v1", dto.ID, "dto = %+v", dto)
	assert.NotNil(t, dto.Description, "dto = %+v", dto)
	assert.Equal(t, "Opis", *dto.Description, "dto = %+v", dto)
	assert.True(t, dto.AllowAbstain, "dto = %+v", dto)
	assert.Equal(t, 1, len(dto.Questions), "dto = %+v", dto)
	got2 := ToDto(Source{})
	assert.Equal(t, 0, len(got2.Questions), "empty dto = %+v", got2)
	assert.Nil(t, got2.EndsAt, "empty dto = %+v", got2)
}

func TestVoterAndOwnBallotDto(t *testing.T) {
	t.Parallel()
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
	assert.Equal(t, "b1", dto.BallotID, "voter dto = %+v", dto)
	assert.Equal(t, "Jan Kowalski", dto.Owner, "voter dto = %+v", dto)
	assert.False(t, dto.FromMeeting, "voter dto = %+v", dto)
	assert.NotNil(t, dto.AccountName, "voter dto = %+v", dto)
	assert.Equal(t, "Jan", *dto.AccountName, "voter dto = %+v", dto)
	assert.NotNil(t, dto.VoterEmail, "voter dto = %+v", dto)
	assert.Equal(t, email, *dto.VoterEmail, "voter dto = %+v", dto)
	assert.Equal(t, ChoiceFor, dto.Answers["q1"], "voter dto answers = %+v", dto)
	assert.Equal(t, ChoiceAbstain, dto.Answers["q2"], "voter dto answers = %+v", dto)
	assert.Equal(t, "1", dto.Apartment.Number, "voter dto answers = %+v", dto)
	assert.NotNil(t, dto.Share, "voter dto answers = %+v", dto)
	assert.Equal(t, 0.25, *dto.Share, "voter dto answers = %+v", dto)

	meeting := ToVoterDto(VoterSource{ID: "b2", Apartment: VoterApartment{Number: "2"}})
	assert.Equal(t, "Brak danych o właścicielu", meeting.Owner, "meeting dto = %+v", meeting)
	assert.True(t, meeting.FromMeeting, "meeting dto = %+v", meeting)
	assert.Nil(t, meeting.AccountName, "meeting dto = %+v", meeting)
	assert.Nil(t, meeting.VoterEmail, "meeting dto = %+v", meeting)
	assert.Equal(t, 0, len(meeting.Answers), "meeting dto = %+v", meeting)

	own := ToOwnBallotDto(OwnBallotSource{
		ID: "b3", ShareRatio: &share, Votes: votes,
		Apartment: labels.Apartment{Address: &address, Building: &building, Number: "1"},
	})
	assert.Equal(t, "b3", own.ID, "own dto = %+v", own)
	assert.True(t, own.FromMeeting, "own dto = %+v", own)
	assert.Equal(t, "Lipowa 5/1", own.Apartment, "own dto = %+v", own)
	assert.Equal(t, ChoiceFor, own.Answers["q1"], "own dto = %+v", own)
	ownAccount := ToOwnBallotDto(OwnBallotSource{ID: "b4", UserID: strptr("u1")})
	assert.False(t, ownAccount.FromMeeting, "account ballot must not be from meeting: %+v", ownAccount)
}

func strptr(value string) *string { return &value }

func TestQuestionResultsAndVoterDtos(t *testing.T) {
	t.Parallel()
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
	require.Equal(t, 2, len(results), "results = %+v", results)
	require.Equal(t, 2, results[0].Counts.For, "results = %+v", results)
	require.Equal(t, 1, results[0].Counts.Against, "results = %+v", results)
	require.Equal(t, 1, results[0].Counts.Abstain, "results = %+v", results)
	assert.Equal(t, 0.6, results[0].Shares.For, "q1 = %+v", results[0])
	assert.Equal(t, 4, results[0].Total, "q1 = %+v", results[0])
	assert.Equal(t, 1.0, results[0].TotalShare, "q1 = %+v", results[0])
	assert.True(t, results[0].Passed, "q1 = %+v", results[0])
	assert.True(t, results[0].CanStillPass, "q1 = %+v", results[0])
	assert.False(t, results[1].Passed, "q2 = %+v", results[1])
	assert.True(t, results[1].CanStillPass, "q2 = %+v", results[1])
	got := ToQuestionResults(nil, nil, nil, 0)
	assert.Equal(t, 0, len(got), "empty results = %+v", got)

	owner := "Jan Kowalski"
	meeting := ToMeetingApartmentDto(OwnedApartment{
		ID: "a1", Owner: &owner,
		Apartment: labels.Apartment{Address: strptr("Lipowa"), Building: strptr("5"), Number: "1"},
	})
	assert.Equal(t, "a1", meeting.ID, "meeting apartment = %+v", meeting)
	assert.NotEqual(t, "", meeting.Label, "meeting apartment = %+v", meeting)

	name := "Jan"
	voter := ToEligibleVoterDto(EligibleVoterSource{
		ID: "u1", Name: &name, Email: "jan@example.com",
		Apartments: []EligibleApartment{
			{OwnedApartment: OwnedApartment{ID: "a1"}, HasBallot: true},
			{OwnedApartment: OwnedApartment{ID: "a2"}, HasBallot: true},
		},
	})
	assert.Equal(t, "Jan", voter.Name, "voter = %+v", voter)
	assert.True(t, voter.HasVoted, "voter = %+v", voter)
	assert.Equal(t, 2, len(voter.Apartments), "voter = %+v", voter)
	pending := ToEligibleVoterDto(EligibleVoterSource{
		ID: "u2", Email: "ola@example.com",
		Apartments: []EligibleApartment{{OwnedApartment: OwnedApartment{ID: "a3"}, HasBallot: false}},
	})
	assert.Equal(t, "ola@example.com", pending.Name, "pending voter = %+v", pending)
	assert.False(t, pending.HasVoted, "pending voter = %+v", pending)
	empty := ToEligibleVoterDto(EligibleVoterSource{ID: "u3", Email: "e@example.com"})
	assert.True(t, empty.HasVoted, "empty voter = %+v", empty)
	assert.Equal(t, 0, len(empty.Apartments), "empty voter = %+v", empty)

	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	ends := now.Add(24 * time.Hour)
	open := ToTenantDto(TenantSource{
		ID: "v1", Title: "Budżet", Status: StatusActive, EndsAt: &ends, HoaName: "Wspólnota",
		ApartmentCount: 2, QuestionCount: 1, BallotCount: 1,
	}, now)
	assert.True(t, open.Open, "open tenant = %+v", open)
	assert.True(t, open.AwaitingVote, "open tenant = %+v", open)
	assert.Equal(t, 1, open.VotedApartmentCount, "open tenant = %+v", open)
	assert.Equal(t, "Wspólnota", open.HoaName, "open tenant = %+v", open)
	done := ToTenantDto(TenantSource{ID: "v2", Status: StatusActive, ApartmentCount: 1, BallotCount: 1}, now)
	assert.True(t, done.Open, "done tenant = %+v", done)
	assert.False(t, done.AwaitingVote, "done tenant = %+v", done)
	closed := ToTenantDto(TenantSource{ID: "v3", Status: StatusClosed, ApartmentCount: 1}, now)
	assert.False(t, closed.Open, "closed tenant = %+v", closed)
	assert.False(t, closed.AwaitingVote, "closed tenant = %+v", closed)
}
