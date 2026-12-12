package test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	apipb "github.com/usememos/memos/proto/gen/api"
	"github.com/usememos/memos/store"
)

func TestListMemosAttachmentFilters(t *testing.T) {
	ctx := context.Background()
	ts := NewTestService(t)
	defer ts.Cleanup()
	owner, err := ts.CreateRegularUser(ctx, "attachment-filters")
	require.NoError(t, err)
	ownerCtx := ts.CreateUserContext(ctx, owner.ID)
	for i, mime := range []string{"", "application/pdf", "image/png"} {
		memo, err := ts.Store.CreateMemo(ctx, &store.Memo{
			UID: fmt.Sprintf("filter-%d", i), CreatorID: owner.ID,
			Content: "no inline image", Visibility: store.Private,
		})
		require.NoError(t, err)
		if mime != "" {
			_, err = ts.Store.CreateAttachment(ctx, &store.Attachment{
				UID: fmt.Sprintf("filter-att-%d", i), CreatorID: owner.ID,
				MemoID: &memo.ID, Type: mime,
			})
			require.NoError(t, err)
		}
	}
	for _, tc := range []struct {
		filter string
		names  []string
	}{
		{"has_attachments", []string{"memos/filter-1", "memos/filter-2"}},
		{"has_image", []string{"memos/filter-2"}},
		{"has_attachments && !has_image", []string{"memos/filter-1"}},
	} {
		t.Run(tc.filter, func(t *testing.T) {
			resp, err := ts.Service.ListMemos(ownerCtx, &apipb.ListMemosRequest{Filter: tc.filter, PageSize: 50})
			require.NoError(t, err)
			names := make([]string, 0, len(resp.Memos))
			for _, memo := range resp.Memos {
				names = append(names, memo.Name)
			}
			require.ElementsMatch(t, tc.names, names)
		})
	}
}

func TestListMemosRelatedRowFilters(t *testing.T) {
	ctx := context.Background()
	ts := NewTestService(t)
	defer ts.Cleanup()
	owner, err := ts.CreateRegularUser(ctx, "related-row-filters")
	require.NoError(t, err)
	ownerCtx := ts.CreateUserContext(ctx, owner.ID)

	createMemo := func(uid string) *store.Memo {
		m, err := ts.Store.CreateMemo(ctx, &store.Memo{
			UID: uid, CreatorID: owner.ID,
			Content: "memo " + uid, Visibility: store.Private,
		})
		require.NoError(t, err)
		return m
	}

	plainMemo := createMemo("rel-plain")
	videoMemo := createMemo("rel-video")
	audioMemo := createMemo("rel-audio")
	reactedMemo := createMemo("rel-reacted")
	commentedMemo := createMemo("rel-commented")
	referencedMemo := createMemo("rel-referenced")

	_, err = ts.Store.CreateAttachment(ctx, &store.Attachment{
		UID: "rel-att-video", CreatorID: owner.ID, MemoID: &videoMemo.ID, Type: "video/mp4",
	})
	require.NoError(t, err)
	_, err = ts.Store.CreateAttachment(ctx, &store.Attachment{
		UID: "rel-att-audio", CreatorID: owner.ID, MemoID: &audioMemo.ID, Type: "audio/mpeg",
	})
	require.NoError(t, err)
	_, err = ts.Store.UpsertReaction(ctx, &store.Reaction{
		CreatorID: owner.ID, MemoID: reactedMemo.ID, ReactionType: "👍",
	})
	require.NoError(t, err)
	_, err = ts.Service.CreateMemo(ownerCtx, &apipb.CreateMemoRequest{
		Memo: &apipb.Memo{
			Parent:     new("memos/" + commentedMemo.UID),
			Content:    "a comment",
			Visibility: apipb.Visibility_PRIVATE,
		},
	})
	require.NoError(t, err)
	_, err = ts.Store.UpsertMemoRelation(ctx, &store.MemoRelation{
		MemoID: plainMemo.ID, RelatedMemoID: referencedMemo.ID, Type: store.MemoRelationReference,
	})
	require.NoError(t, err)

	for _, tc := range []struct {
		filter string
		names  []string
	}{
		{"has_video", []string{"memos/rel-video"}},
		{"has_audio", []string{"memos/rel-audio"}},
		{"has_reactions", []string{"memos/rel-reacted"}},
		{"has_comments", []string{"memos/rel-commented"}},
		{"has_video || has_audio", []string{"memos/rel-video", "memos/rel-audio"}},
	} {
		t.Run(tc.filter, func(t *testing.T) {
			resp, err := ts.Service.ListMemos(ownerCtx, &apipb.ListMemosRequest{Filter: tc.filter, PageSize: 50})
			require.NoError(t, err)
			names := make([]string, 0, len(resp.Memos))
			for _, memo := range resp.Memos {
				names = append(names, memo.Name)
			}
			require.ElementsMatch(t, tc.names, names)
		})
	}
}
