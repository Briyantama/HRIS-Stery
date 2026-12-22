package document_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/HRIS-Stery/internal/testdb"
	"github.com/Briyantama/HRIS-Stery/services/document/application/commands"
	"github.com/Briyantama/HRIS-Stery/services/document/application/queries"
	"github.com/Briyantama/HRIS-Stery/services/document/domain"
	"github.com/Briyantama/HRIS-Stery/services/document/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/objstore"
)

func TestDocumentRollback_EndToEnd(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	store := objstore.NewMemory()
	docs := postgres.NewDocumentRepository(pool)
	versions := postgres.NewDocumentVersionRepository(pool)

	upload := commands.NewUploadDocumentHandler(docs, store, "hris-test")
	createVer := commands.NewCreateDocumentVersionHandler(docs, versions)
	rollback := commands.NewRollbackDocumentVersionHandler(docs, versions, createVer)
	meta := queries.NewGetDocumentMetadataHandler(docs, versions)
	download := queries.NewGetDownloadURLHandler(docs, versions, store)

	tenantA := uuid.NewV7().String()
	tenantB := uuid.NewV7().String()
	actorID := uuid.NewV7().String()
	entityID := uuid.NewV7().String()
	hrViewer := domain.Viewer{UserID: actorID, HR: true}

	// 1. Upload document (v1): returns presigned upload URL and persists document + v1 metadata.
	up, err := upload.Handle(ctx, commands.UploadDocumentCommand{
		TenantID:       tenantA,
		UploadedBy:     actorID,
		EntityType:     string(domain.EntityTypeEmployee),
		EntityID:       entityID,
		FileName:       "contract.pdf",
		MimeType:       "application/pdf",
		SizeBytes:      1024,
		Classification: string(domain.ClassificationConfidential),
		RetentionDays:  365,
	})
	if err != nil {
		t.Fatalf("upload v1: %v", err)
	}
	if up.DocumentID == "" || up.PresignedURL == "" {
		t.Fatalf("upload result missing document_id or presigned_url: %+v", up)
	}

	tidA, err := domain.NewTenantID(tenantA)
	if err != nil {
		t.Fatalf("parse tenantA: %v", err)
	}
	docID, err := domain.NewDocumentIDFromString(up.DocumentID)
	if err != nil {
		t.Fatalf("parse document_id: %v", err)
	}
	v1Key := domain.ObjectKey(tidA, domain.EntityTypeEmployee, entityID, docID, 1)
	if got := store.KeyOf(objstore.PresignedRequest{URL: up.PresignedURL}); got != v1Key {
		t.Fatalf("v1 presigned upload key = %q, want %q", got, v1Key)
	}

	m1, err := meta.Handle(ctx, queries.GetDocumentMetadataQuery{
		TenantID:        tenantA,
		Viewer:          hrViewer,
		DocumentID:      up.DocumentID,
		IncludeVersions: true,
	})
	if err != nil {
		t.Fatalf("metadata after v1: %v", err)
	}
	if m1.Document.CurrentVersion != 1 || m1.Document.TotalVersions != 1 || len(m1.Versions) != 1 {
		t.Fatalf("v1 metadata: current=%d total=%d versions=%d; want 1, 1, 1",
			m1.Document.CurrentVersion, m1.Document.TotalVersions, len(m1.Versions))
	}
	if m1.Versions[0].VersionNumber != 1 || m1.Versions[0].SizeBytes != 1024 {
		t.Fatalf("v1 version row = %+v; want version 1 size 1024", m1.Versions[0])
	}

	// 2. Create v2 with a distinct object key: updates current version to 2.
	v2Key := domain.ObjectKey(tidA, domain.EntityTypeEmployee, entityID, docID, 2)
	v2, err := createVer.Handle(ctx, commands.CreateDocumentVersionCommand{
		TenantID:   tenantA,
		DocumentID: up.DocumentID,
		ObjectKey:  v2Key,
		SizeBytes:  2048,
		CreatedBy:  actorID,
	})
	if err != nil {
		t.Fatalf("create v2: %v", err)
	}
	if v2.VersionNumber != 2 {
		t.Fatalf("v2 version_number = %d, want 2", v2.VersionNumber)
	}

	dlV2, err := download.Handle(ctx, queries.GetDownloadURLQuery{
		TenantID:   tenantA,
		Viewer:     hrViewer,
		DocumentID: up.DocumentID,
	})
	if err != nil {
		t.Fatalf("download url for v2: %v", err)
	}
	if got := store.KeyOf(objstore.PresignedRequest{URL: dlV2.URL}); got != v2Key {
		t.Fatalf("v2 download key = %q, want %q", got, v2Key)
	}

	// 3. Rollback to v1: creates v3 pointing to v1's object key (history preserved) and GetDownloadURL presigns v1's key.
	v3, err := rollback.Handle(ctx, commands.RollbackDocumentVersionCommand{
		TenantID:      tenantA,
		DocumentID:    up.DocumentID,
		VersionNumber: 1,
		ActorID:       actorID,
	})
	if err != nil {
		t.Fatalf("rollback to v1: %v", err)
	}
	if v3.VersionNumber != 3 {
		t.Fatalf("rollback version_number = %d, want 3", v3.VersionNumber)
	}

	m3, err := meta.Handle(ctx, queries.GetDocumentMetadataQuery{
		TenantID:        tenantA,
		Viewer:          hrViewer,
		DocumentID:      up.DocumentID,
		IncludeVersions: true,
	})
	if err != nil {
		t.Fatalf("metadata after rollback: %v", err)
	}
	if m3.Document.CurrentVersion != 3 || m3.Document.TotalVersions != 3 || len(m3.Versions) != 3 {
		t.Fatalf("v3 metadata: current=%d total=%d versions=%d; want 3, 3, 3",
			m3.Document.CurrentVersion, m3.Document.TotalVersions, len(m3.Versions))
	}
	for i, wantNum := range []int32{3, 2, 1} {
		if m3.Versions[i].VersionNumber != wantNum {
			t.Fatalf("versions[%d].VersionNumber = %d, want %d", i, m3.Versions[i].VersionNumber, wantNum)
		}
	}

	dlV3, err := download.Handle(ctx, queries.GetDownloadURLQuery{
		TenantID:   tenantA,
		Viewer:     hrViewer,
		DocumentID: up.DocumentID,
	})
	if err != nil {
		t.Fatalf("download url after rollback: %v", err)
	}
	if got := store.KeyOf(objstore.PresignedRequest{URL: dlV3.URL}); got != v1Key {
		t.Fatalf("post-rollback download key = %q, want v1 key %q", got, v1Key)
	}

	// 4. Cross-tenant rollback attempt must fail with ErrDocumentNotFound (RLS + tenant check) and leave history untouched.
	_, err = rollback.Handle(ctx, commands.RollbackDocumentVersionCommand{
		TenantID:      tenantB,
		DocumentID:    up.DocumentID,
		VersionNumber: 1,
		ActorID:       actorID,
	})
	if !errors.Is(err, domain.ErrDocumentNotFound) {
		t.Fatalf("cross-tenant rollback err = %v, want %v", err, domain.ErrDocumentNotFound)
	}

	mAfter, err := meta.Handle(ctx, queries.GetDocumentMetadataQuery{
		TenantID:        tenantA,
		Viewer:          hrViewer,
		DocumentID:      up.DocumentID,
		IncludeVersions: true,
	})
	if err != nil {
		t.Fatalf("metadata after cross-tenant attempt: %v", err)
	}
	if mAfter.Document.CurrentVersion != 3 || mAfter.Document.TotalVersions != 3 || len(mAfter.Versions) != 3 {
		t.Fatalf("cross-tenant rollback mutated state: current=%d total=%d versions=%d",
			mAfter.Document.CurrentVersion, mAfter.Document.TotalVersions, len(mAfter.Versions))
	}
}
