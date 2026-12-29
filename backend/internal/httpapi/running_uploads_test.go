package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	block = 4096
	large = 1_000_000
)

func (in *instance) hurry(lease time.Duration, progress int64) {
	in.app.API.Objects.Pace = objects.Pace{Report: 20 * time.Millisecond, Renewal: 250 * time.Millisecond, Lease: lease, Progress: progress}
}

func (s sending) drip(enough func() bool) (r response, ended bool) {
	return s.feed(block, 20*time.Millisecond, enough)
}

func (s sending) feed(size int, every time.Duration, enough func() bool) (r response, ended bool) {
	for !enough() {
		select {
		case r := <-s.answer:
			return r, true
		case <-time.After(every):
			_, _ = io.WriteString(s.body, strings.Repeat("x", size))
		}
	}
	return r, false
}

func later(wait time.Duration) func() bool {
	until := time.Now().Add(wait)
	return func() bool { return time.Now().After(until) }
}

func (r response) stopped(code string) bool {
	if status, s3Code, found := strings.Cut(code, " S3 "); found {
		return fmt.Sprint(r.StatusCode) == status && r.s3Code() == s3Code
	}
	return strings.Contains(string(r.body), `"code":"`+code+`"`)
}

func (u uploads) signed(key string) string {
	u.in.t.Helper()
	return u.presign(object{"method": "PUT", "key": key}).str("url")
}

func (u uploads) arriving(key string, length int) map[string]func() sending {
	return map[string]func() sending{
		"browser":    func() sending { return u.hold(u.file(key), length, block) },
		"API key":    func() sending { return u.key.hold(u.file(key), length, block) },
		"part":       func() sending { return u.hold(u.begin(key)+"/parts/1", length, block) },
		"signed URL": func() sending { return u.in.visitor().hold(u.signed(key), length, block) },
		"S3":         func() sending { return u.s3.hold(u.signedS3(key), length, block) },
		"S3 part":    func() sending { return u.s3.hold(u.signedS3(u.startS3(key)+"&partNumber=1"), length, block) },
	}
}

func inTime(way string) string {
	if strings.HasPrefix(way, "S3") {
		return "400 S3 RequestTimeout"
	}
	return "upload_timeout"
}

func TestAnUploadThatOnlyHoldsRoomEnds(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 50*large)
	places := owner.siblings(3)
	in.hurry(time.Hour, 100*block)
	type running struct {
		sending
		name, code string
	}
	var all []running
	add := func(name, code string, s sending) { all = append(all, running{s, name, code}) }
	for way, begin := range places[0].uploads().arriving("slow", large) {
		add(way, inTime(way), begin())
	}
	add("browser without a length", "upload_timeout", places[1].hold(places[1].file("slow"), -1, block))
	add("fast at the start", "upload_timeout", places[1].hold(places[1].file("fast"), large, 120*block))
	for _, upload := range all {
		r, _ := upload.drip(later(30 * time.Second))
		if !r.stopped(upload.code) || !strings.Contains(string(r.body), "too slow. At least 409600 bytes") {
			t.Errorf("%s = %d %s", upload.name, r.StatusCode, r.body)
		}
	}
	owner.uses(0, 0)

	in.hurry(time.Hour, large)
	for way, begin := range places[2].uploads().arriving("rest", 2*block) {
		upload := begin()
		time.Sleep(300 * time.Millisecond)
		if r := upload.finish(block); r.StatusCode >= 300 {
			t.Errorf("%s: the rest of an upload = %d %s", way, r.StatusCode, r.body)
		}
	}
	in.adds()
}

type impatient struct{ http.ResponseWriter }

func (w impatient) SetReadDeadline(until time.Time) error {
	if time.Until(until) > 30*time.Second {
		until = until.Add(400*time.Millisecond - time.Minute)
	}
	return http.NewResponseController(w.ResponseWriter).SetReadDeadline(until)
}

func (w impatient) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func TestOnlyAClientThatLeavesIsLoggedAsGone(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 50*large)
	place := owner.uploads()
	in.hurry(time.Hour, 1)
	patient := in.server.Config.Handler
	in.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { patient.ServeHTTP(impatient{w}, r) })
	silent := map[string]sending{
		"browser without a length": place.hold(place.file("silent"), -1, block),
		"share":                    place.holdAs("POST", place.at("/shares?filename=silent"), large, block),
		"form":                     place.holdAs("POST", place.at("/shares"), -1, 1, "Content-Type: multipart/form-data; boundary=b"),
		"S3 list of parts":         place.s3.holdAs("POST", place.s3.prepare(presigned, "POST", "/"+place.name+"/"+place.startS3("list"), "").URL.String(), block, 1),
	}
	for way, begin := range place.arriving("silent", large) {
		silent[way] = begin()
	}
	for way, upload := range silent {
		status := 408
		if strings.HasPrefix(way, "S3") {
			status = 400
		}
		select {
		case r := <-upload.answer:
			if r.StatusCode != status || !r.stopped(inTime(way)) || !strings.Contains(string(r.body), "Nothing arrived for a minute") {
				t.Errorf("%s = %d %s", way, r.StatusCode, r.body)
			}
		case <-time.After(30 * time.Second):
			t.Errorf("%s has no answer", way)
		}
	}
	reader, writer := io.Pipe()
	go func() {
		_, _ = io.WriteString(writer, strings.Repeat("x", block))
		time.Sleep(5 * time.Second)
		writer.Close()
	}()
	overTLS := func(o *s3.Options) { o.BaseEndpoint = new(strings.Replace(s3Origin, "http:", "https:", 1)) }
	_, err := place.s3.sdk(overTLS).PutObject(t.Context(), &s3.PutObjectInput{Bucket: &place.name, Key: new("sdk"), Body: reader, ContentLength: new(int64(large))})
	wantS3(t, err, 400, "RequestTimeout")
	owner.uses(0, 0)
	in.adds()
	in.server.Config.Handler = patient
	gone := func() bool { return strings.Contains(in.logs.String(), `"status":499`) }
	if gone() {
		t.Error("a silent sender is logged as gone")
	}

	leaver, dialed := in.keyClient(place.key.apiKey), make(chan net.Conn, 1)
	line := leaver.http.Transport.(*http.Transport)
	dial := line.DialContext
	line.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, address)
		dialed <- conn
		return conn, err
	}
	line.DialTLSContext = line.DialContext
	leaver.hold(place.file("left"), large, block)
	in.eventually("the upload arrives", func() bool { return in.temporary() == 1 })
	conn := (<-dialed).(*net.TCPConn)
	if err := conn.SetLinger(0); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	in.eventually("a client that left is logged as gone", gone)
	owner.uses(0, 0)
}

func TestASlowSenderDoesNotWaitForTheAnswer(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 50*large)
	places := owner.siblings(2)
	var senders sync.WaitGroup
	answered := func(name, code, message string, upload sending) {
		senders.Go(func() {
			if r, ended := upload.feed(1, 100*time.Millisecond, later(25*time.Second)); !ended || !r.stopped(code) || !strings.Contains(string(r.body), message) {
				t.Errorf("%s = %t %s", name, ended, r.body)
			}
		})
	}
	in.hurry(time.Hour, 0)
	ended := places[0].uploads()
	for way, begin := range ended.arriving("ended", 60*block) {
		code := "upload_ended"
		if strings.HasPrefix(way, "S3") {
			code = "403 S3 AccessDenied"
		}
		answered(way, code, "manages the quotas", begin())
	}
	owner.uses(0, 6*60*block)
	owner.want(200, "POST", owner.within("/running-uploads/end"), object{"ids": owner.running(owner.client).items("data", "id")})
	senders.Wait()
	owner.uses(0, 0)

	in.hurry(time.Hour, 100*block)
	slow := places[1].uploads()
	for way, begin := range slow.arriving("slow", 60*block) {
		answered(way, inTime(way), "too slow", begin())
	}
	answered("browser without a length", "upload_timeout", "too slow", slow.hold(slow.file("slow"), -1, block))
	senders.Wait()
	owner.uses(0, 0)
	in.adds()
}

func TestAnUploadEndsWithItsLease(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 50*large)
	in.hurry(600*time.Millisecond, 1)
	for way, begin := range owner.uploads().arriving("long", large) {
		began := time.Now()
		r, _ := begin().drip(later(30 * time.Second))
		if !r.stopped(inTime(way)) || !strings.Contains(string(r.body), "Use a multipart upload") || time.Since(began) < 500*time.Millisecond {
			t.Errorf("%s after %s = %d %s", way, time.Since(began), r.StatusCode, r.body)
		}
	}
	owner.uses(0, 0)
	in.adds()
}

func TestAnUploadEndsWithTheAccessOfItsSender(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100*large)
	in.hurry(time.Hour, 1)
	place := owner.uploads()
	leaver, signedOut := owner.join("lea", "developer"), owner.join("sam", "developer")
	keyID, token := owner.key(authz.Set{authz.ObjectRead, authz.ObjectWrite}, nil)
	signerID, signerToken := owner.key(authz.Set{authz.ObjectRead, authz.ObjectWrite}, nil)
	signed := in.keyClient(signerToken).want(200, "POST", owner.at("/presign"), object{"method": "PUT", "key": "signed", "expires_in_seconds": 60}).str("url")
	robot := owner.serviceAccount("robot", owner.role("developer"))
	_, automated := owner.serviceKey(robot, authz.Set{authz.ObjectWrite}, nil)
	parts := owner.uploads()
	for name, tc := range map[string]struct {
		upload sending
		code   string
	}{
		"left":            {leaver.hold(owner.file("left"), large, block), "not_found"},
		"signed out":      {signedOut.hold(owner.begin("out")+"/parts/1", large, block), "unauthenticated"},
		"revoked key":     {in.keyClient(token).hold(owner.file("key"), large, block), "invalid_api_key"},
		"signed URL":      {in.visitor().hold(signed, large, block), "signature_revoked"},
		"service account": {in.keyClient(automated).hold(owner.file("robot"), large, block), "invalid_api_key"},
		"S3":              {place.s3.hold(place.signedS3("s3"), large, block), "403 S3 InvalidAccessKeyId"},
		"S3 part":         {parts.s3.hold(parts.signedS3(parts.startS3("s3-part")+"&partNumber=1"), large, block), "403 S3 InvalidAccessKeyId"},
	} {
		if r, stopped := tc.upload.drip(later(700 * time.Millisecond)); stopped {
			t.Errorf("%s ended early: %d %s", name, r.StatusCode, r.body)
			continue
		}
		switch name {
		case "left":
			owner.want(204, "DELETE", owner.within("/members/"+leaver.userID), nil)
		case "signed out":
			signedOut.want(204, "POST", "/auth/logout", nil)
		case "revoked key":
			owner.want(204, "DELETE", owner.within("/api-keys/"+keyID), nil)
		case "signed URL":
			owner.want(204, "DELETE", owner.within("/api-keys/"+signerID), nil)
		case "service account":
			owner.want(200, "POST", owner.within("/service-accounts/"+robot+"/disable"), nil)
		case "S3":
			owner.want(204, "DELETE", owner.within("/s3-keys/"+place.s3.keyID), nil)
		case "S3 part":
			owner.want(204, "DELETE", owner.within("/s3-keys/"+parts.s3.keyID), nil)
		}
		r, _ := tc.upload.drip(later(30 * time.Second))
		disabledBetweenBothChecks := name == "service account" && r.stopped("not_found")
		if !r.stopped(tc.code) && !disabledBetweenBothChecks {
			t.Errorf("%s = %d %s, want %s", name, r.StatusCode, r.body, tc.code)
		}
	}
	owner.uses(0, 0)
	in.adds()
}

func TestOneLinkHoldsRoomForThreeUploads(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100*large)
	places := owner.siblings(3)
	links := map[string]func(place uploads, key string) string{
		"signed URL": func(place uploads, key string) string { return place.signed(key) },
		"S3":         func(place uploads, key string) string { return place.signedS3(key) },
		"S3 part":    func(place uploads, key string) string { return place.signedS3(place.startS3(key) + "&partNumber=1") },
	}
	for way, sign := range links {
		place := places[0].uploads()
		places = places[1:]
		who, link, code := in.visitor(), sign(place, "a"), "too_many_uploads"
		if strings.HasPrefix(way, "S3") {
			who, code = place.s3.client, "503 S3 SlowDown"
		}
		held := make([]sending, 3)
		for i := range held {
			held[i] = who.hold(link, large, block)
		}
		holds := func(uploads int) {
			t.Helper()
			in.eventually(fmt.Sprint(uploads, " uploads hold room"), func() bool {
				return in.count(`SELECT coalesce(sum(bytes), 0)::bigint FROM upload_reservations`) == uploads*large
			})
		}
		small := func(link string) response { return who.hold(link, 2*block, block).finish(block) }
		holds(3)
		if r := small(link); !r.stopped(code) || !strings.Contains(string(r.body), "receiving 3 uploads already") {
			t.Errorf("%s: a fourth upload = %d %s", way, r.StatusCode, r.body)
		}
		if r := small(sign(place, "b")); r.StatusCode >= 300 {
			t.Errorf("%s: another link = %d %s", way, r.StatusCode, r.body)
		}
		for i, upload := range held {
			upload.body.CloseWithError(io.ErrUnexpectedEOF)
			<-upload.answer
			holds(2 - i)
			if r := small(link); r.StatusCode >= 300 {
				t.Errorf("%s: an upload after one has ended = %d %s", way, r.StatusCode, r.body)
			}
		}
	}
	place := owner.uploads()
	held := make([]sending, 5)
	for i := range held {
		held[i] = place.key.hold(place.file("a"), 2*block, block)
	}
	in.eventually("five uploads of a key are running", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 5 })
	for _, upload := range held {
		if r := upload.finish(block); r.StatusCode >= 300 {
			t.Errorf("a key = %d %s", r.StatusCode, r.body)
		}
	}
	in.adds()
}

func (tn tenant) running(who *client) response {
	tn.in.t.Helper()
	return who.want(200, "GET", tn.within("/running-uploads"), nil)
}

func TestOwnersSeeAndEndRunningUploads(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("nora")
	admin.quota(owner.org, nil, 100*large)
	admin.quota(stranger.org, nil, 100*large)
	owner.put("replaced", "x")
	place := owner.uploads()
	dave := owner.join("dave", "developer")
	_, token := owner.key(signs, nil)
	link, _ := owner.signedBy(in.keyClient(token), "PUT", 60)
	doomed := owner.siblings(1)[0]
	prefix := func(token string) string {
		return in.text(`SELECT prefix FROM api_keys WHERE starts_with($1, prefix)`, token)
	}
	uploads := []struct {
		sending
		key, sentBy, usedKey, code string
		size                       int
		part, files                any
	}{
		{dave.hold(owner.file("video/intro.mp4"), 6*large, block), "video/intro.mp4", "user dave", "", "upload_ended", 6 * large, nil, 1.0},
		{place.s3.hold(place.signedS3(place.startS3("s3-parts")+"&partNumber=7"), 5*large, block), "s3-parts", "s3_key s3", "s3 " + place.s3.accessKey + " olive", "403 S3 AccessDenied", 5 * large, 7.0, 0.0},
		{in.visitor().hold(link, 4*large, block), "a.txt", "signed_url Signed URL", "key " + prefix(token) + " <nil>", "upload_ended", 4 * large, nil, 1.0},
		{place.key.hold(owner.file("replaced"), 3*large, block), "replaced", "api_key key", "key " + prefix(place.key.apiKey) + " olive", "upload_ended", 3 * large, nil, 0.0},
		{doomed.hold(doomed.begin("lost")+"/parts/2", 2*large, block), "lost", "user olive", "", "not_found", 2 * large, 2.0, 0.0},
	}
	foreign := stranger.hold(stranger.file("theirs"), large, block)
	in.eventually("six uploads are running", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 6 })
	owner.want(204, "DELETE", doomed.at(""), nil)

	var ids []string
	for cursor := ""; ; {
		r := owner.want(200, "GET", owner.within("/running-uploads?limit=2"+cursor), nil)
		if r.value("total.uploads") != 5.0 || r.value("total.held_bytes") != 20.0*large || r.value("total.held_objects") != 2.0 {
			t.Errorf("totals = %s", r.body)
		}
		for i := range r.items("data", "id") {
			row := fmt.Sprintf("data.%d.", i)
			want := uploads[len(ids)]
			ids = append(ids, r.str(row+"id"))
			sentBy, usedKey := r.str(row+"sent_by.type")+" "+r.str(row+"sent_by.name"), ""
			if r.value(row+"used_key") != nil {
				usedKey = fmt.Sprint(r.value(row+"used_key.name"), " ", r.value(row+"used_key.prefix"), " ", r.value(row+"used_key.owner"))
			}
			if r.str(row+"key") != want.key || r.value(row+"held_bytes") != float64(want.size) || r.value(row+"held_objects") != want.files || r.value(row+"part_number") != want.part ||
				sentBy != want.sentBy || usedKey != want.usedKey || r.str(row+"project.slug") != "app" {
				t.Errorf("upload %s = %s", want.key, r.body)
			}
			if deleted := r.value(row+"bucket") == nil; deleted != (want.key == "lost") || !deleted && r.str(row+"bucket.name") != "files" {
				t.Errorf("bucket of %s = %s", want.key, r.body)
			}
		}
		if strings.Contains(string(r.body), "theirs") || strings.Contains(string(r.body), "signature") {
			t.Errorf("the list has too much: %s", r.body)
		}
		if r.value("next_cursor") == nil {
			break
		}
		cursor = "&cursor=" + r.str("next_cursor")
	}
	if len(ids) != len(uploads) {
		t.Fatalf("%d uploads are listed", len(ids))
	}
	theirs := stranger.running(stranger.client).str("data.0.id")

	in.app.API.Objects.Pace.Report = time.Millisecond
	end := func(who *client, tn tenant, ids ...string) response {
		return who.send("POST", tn.within("/running-uploads/end"), object{"ids": ids})
	}
	for who, code := range map[*client]string{dave: "permission_denied", stranger.client: "not_found", in.keyClient(token): "session_required", in.visitor(): "unauthenticated"} {
		if r := end(who, owner, ids...); r.str("code") != code {
			t.Errorf("end = %s, want %s", r.body, code)
		}
		if r := who.send("GET", owner.within("/running-uploads"), nil); r.str("code") != code {
			t.Errorf("list = %s, want %s", r.body, code)
		}
	}
	for _, wrong := range [][]string{{}, {"a"}, slices.Repeat([]string{theirs}, 201)} {
		if r := end(owner.client, owner, wrong...); r.str("code") != "validation_failed" {
			t.Errorf("%d IDs = %s", len(wrong), r.body)
		}
	}

	r := end(owner.client, owner, ids[0], theirs, strings.ToUpper(ids[0]), ids[1])
	if ended := r.items("ended", ""); !slices.Equal(ended, ids[:2]) || !slices.Equal(r.items("not_running", ""), []string{theirs}) || r.value("total.held_bytes") != 11.0*large || r.value("total.uploads") != 2.0 {
		t.Errorf("ended = %s", r.body)
	}
	if left := owner.running(owner.client); !slices.Equal(left.items("data", "id"), ids[2:]) || left.value("total.uploads") != 3.0 {
		t.Errorf("left = %s", left.body)
	}
	if again := end(owner.client, owner, ids[0]); len(again.items("ended", "")) != 0 || len(again.items("not_running", "")) != 1 || again.value("total.uploads") != 0.0 {
		t.Errorf("ended twice = %s", again.body)
	}
	for _, upload := range uploads[:2] {
		if r, stopped := upload.drip(later(5 * time.Second)); !stopped || !r.stopped(upload.code) || !strings.Contains(string(r.body), "manages the quotas") {
			t.Errorf("%s = %t %s", upload.key, stopped, r.body)
		}
	}
	owner.uses(1, 9*large)
	if n := in.count(`SELECT count(*) FROM multipart_uploads`); n != 1 {
		t.Errorf("%d multipart uploads are left", n)
	}

	in.app.API.Objects.Pace.Report = time.Hour
	end(owner.client, owner, ids[2:]...)
	for _, upload := range uploads[2:] {
		if r := upload.finish(upload.size - block); !r.stopped(upload.code) {
			t.Errorf("%s, sent to its end = %d %s", upload.key, r.StatusCode, r.body)
		}
	}
	owner.uses(1, 0)
	if r := owner.want(200, "GET", owner.at("/objects?prefix="), nil); !slices.Equal(r.items("data", "key"), []string{"replaced"}) {
		t.Errorf("files = %s", r.body)
	}
	events := owner.want(200, "GET", owner.within("/audit-events?action=upload.end"), nil)
	names := events.items("data", "action")
	for i := range names {
		names[i] = events.str(fmt.Sprintf("data.%d.resource.name", i))
	}
	first := fmt.Sprintf("data.%d.", slices.Index(names, "video/intro.mp4"))
	if slices.Sort(names); !slices.Equal(names, []string{"a.txt", "lost", "replaced", "s3-parts", "video/intro.mp4"}) || events.str(first+"actor.name") != "olive" ||
		events.str(first+"metadata.bucket") != "files" || events.value(first+"metadata.held_bytes") != 6.0*large || events.str(first+"metadata.sent_by.name") != "dave" {
		t.Errorf("events = %s", events.body)
	}
	if strings.Contains(string(events.body), "signature=") {
		t.Errorf("an event has the address of a link: %s", events.body)
	}
	if r := foreign.finish(large - block); r.StatusCode != 201 {
		t.Errorf("the upload of another organization = %d %s", r.StatusCode, r.body)
	}
	in.adds()
}

func TestRunningUploadsNameOnlyWhatTheCallerReads(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100*large)
	secret := owner.buckets(2)
	withKey, withS3 := secret[0].uploads(), secret[1].uploads()
	withKey.key.hold(withKey.file("salaries.pdf"), 2*large, block)
	withS3.s3.hold(withS3.signedS3("merger.pdf"), large, block)
	in.eventually("two uploads are running", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 2 })
	keeper := owner.join("kim", "viewer")
	onlyQuotas := owner.customRole("Quotas", authz.QuotaManage)
	change := func(role string) {
		owner.want(200, "PATCH", owner.within("/members/"+keeper.userID), object{"role_id": role})
	}
	sees := func(row int, project, bucket, key any) {
		t.Helper()
		r := owner.running(keeper)
		got := []any{r.value(fmt.Sprintf("data.%d.project", row)), r.value(fmt.Sprintf("data.%d.bucket", row)), r.value(fmt.Sprintf("data.%d.key", row))}
		for i, name := range []string{"slug", "name"} {
			if place, ok := got[i].(map[string]any); ok {
				got[i] = place[name]
			}
		}
		if !slices.Equal(got, []any{project, bucket, key}) || r.value("total.uploads") != 2.0 {
			t.Errorf("row %d = %v, want %v, %v and %v: %s", row, got, project, bucket, key, r.body)
		}
	}
	prefix := in.text(`SELECT prefix FROM api_keys WHERE starts_with($1, prefix)`, withKey.key.apiKey)
	knows := func(want ...any) {
		t.Helper()
		r := owner.running(keeper)
		var got []any
		for _, field := range []string{"used_key.name", "sent_by", "used_key.prefix", "used_key.owner"} {
			for _, row := range []string{"data.0.", "data.1."} {
				value := r.value(row + field)
				if sender, ok := value.(map[string]any); ok {
					value = sender["name"]
				}
				got = append(got, value)
			}
		}
		if !slices.Equal(got, append([]any{"key", "s3"}, want...)) {
			t.Errorf("senders and keys = %v, want %v: %s", got, want, r.body)
		}
	}
	change(onlyQuotas)
	sees(0, nil, nil, nil)
	sees(1, nil, nil, nil)
	knows(nil, nil, nil, nil, nil, nil)
	change(owner.customRole("Members", authz.QuotaManage, authz.MemberRead))
	knows("key", "s3", nil, nil, nil, nil)
	change(owner.customRole("Keys", authz.QuotaManage, authz.APIKeyRead))
	knows(nil, nil, prefix, withS3.s3.accessKey, "olive", "olive")
	change(owner.customRole("Projects", authz.QuotaManage, authz.ProjectRead))
	sees(0, "app", nil, nil)
	change(owner.customRole("Buckets", authz.QuotaManage, authz.ProjectRead, authz.BucketRead))
	sees(0, "app", "bucket-0", nil)
	change(onlyQuotas)
	secret[1].give("member", keeper.userID, owner.role("viewer"))
	sees(0, nil, nil, nil)
	sees(1, "other-1", "bucket-1", "merger.pdf")
	knows(nil, nil, nil, nil, nil, nil)
	ids := owner.running(keeper).items("data", "id")
	if r := keeper.want(200, "POST", owner.within("/running-uploads/end"), object{"ids": ids}); len(r.items("ended", "")) != 2 || strings.Contains(string(r.body), "salaries") {
		t.Errorf("ended = %s", r.body)
	}
}

type slowStorage struct {
	storage.Driver
	stored func(ctx context.Context)
}

func (d slowStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Written, error) {
	written, err := d.Driver.Put(ctx, key, r)
	if err == nil {
		d.stored(ctx)
	}
	return written, err
}

func (d slowStorage) PutPart(ctx context.Context, key, uploadID string, number int, r io.Reader) (storage.Part, storage.Written, error) {
	part, written, err := d.Driver.PutPart(ctx, key, uploadID, number, r)
	if err == nil {
		d.stored(ctx)
	}
	return part, written, err
}

func TestAnUploadIsSavedOnlyIfItStillHoldsItsRoom(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 50*large)
	expire := func() {
		in.exec(`UPDATE upload_reservations SET expires_at = now()`)
		in.sweep()
	}
	stored := func(context.Context) {
		owner.want(200, "POST", owner.within("/running-uploads/end"), object{"ids": []string{in.text(`SELECT id::text FROM upload_reservations`)}})
		expire()
	}
	in.wrap = func(d storage.Driver) storage.Driver {
		return slowStorage{d, func(ctx context.Context) { stored(ctx) }}
	}
	in.boot()
	place := owner.uploads()
	for _, way := range ways {
		if way == "S3 copy" {
			continue
		}
		if r := place.send(way, "ended", strings.Repeat("x", large)); !r.stopped(inTime(way)) || !strings.Contains(string(r.body), "lost the room") {
			t.Errorf("%s: an upload that was ended while it was stored = %d %s", way, r.StatusCode, r.body)
		}
	}
	growing := place.hold(place.file("ended"), -1, block)
	owner.uses(0, 2*block)
	stored(t.Context())
	stored = func(context.Context) {}
	owner.uses(0, 0)
	if r := growing.finish(large); !r.stopped("upload_timeout") {
		t.Errorf("an ended upload that needs more room = %d %s", r.StatusCode, r.body)
	}
	in.sweep()
	if on := in.storedBytes(); on != 0 {
		t.Errorf("%d bytes on the disk", on)
	}
	owner.has(0, 0)

	in.hurry(time.Hour, 1)
	stored = func(context.Context) {
		in.exec(`UPDATE upload_reservations SET expires_at = now() + interval '1 second'`)
		in.eventually("the room is kept", func() bool {
			return in.count(`SELECT count(*) FROM upload_reservations WHERE expires_at > now() + interval '10 minutes'`) == 1
		})
		in.sweep()
	}
	for i, way := range ways {
		if way == "S3 copy" {
			continue
		}
		if r := place.send(way, fmt.Sprint("slow-", i), strings.Repeat("x", large)); r.StatusCode >= 300 {
			t.Errorf("%s into slow storage = %d %s", way, r.StatusCode, r.body)
		}
	}
	in.hurry(500*time.Millisecond, 1)
	stored = func(context.Context) {
		in.eventually("the request is too old", func() bool {
			return in.count(`SELECT count(*) FROM upload_reservations WHERE started_at < now() - interval '500 milliseconds'`) == 1
		})
		in.exec(`UPDATE upload_reservations SET expires_at = now()`)
		time.Sleep(600 * time.Millisecond)
		in.sweep()
	}
	if r := place.send("browser", "endless", strings.Repeat("x", large)); !r.stopped("upload_timeout") {
		t.Errorf("an upload into storage that takes too long = %d %s", r.StatusCode, r.body)
	}
	in.adds()
}

func TestTheOperatorEndsRunningUploadsWithoutNames(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, neighbour := in.tenant("olive"), in.tenant("nora")
	admin.quota(owner.org, nil, 100*large)
	admin.quota(neighbour.org, nil, 100*large)
	in.hurry(time.Hour, 1)
	at := "/admin/organizations/" + owner.org + "/running-uploads"
	nothing := object{"uploads": 0.0, "held_bytes": 0.0, "held_objects": 0.0}
	numbers := func(r response, want object) {
		t.Helper()
		for name, value := range want {
			if r.value(name) != value {
				t.Errorf("numbers = %s, want %v", r.body, want)
			}
		}
	}
	numbers(admin.want(200, "GET", at, nil), nothing)
	numbers(admin.want(200, "POST", at+"/end", nil), nothing)
	if n := in.logged(owner.org, "organization.uploads_end") + in.logged(nil, "organization.uploads_end"); n != 0 {
		t.Errorf("%d events for nothing", n)
	}
	place := owner.uploads()
	browser, inS3 := place.hold(place.file("salaries.pdf"), large, block), place.s3.hold(place.signedS3(place.startS3("b")+"&partNumber=1"), large, block)
	other := neighbour.hold(neighbour.file("a"), 2*block, block)
	held := object{"uploads": 2.0, "held_bytes": 2.0 * large, "held_objects": 1.0}
	in.eventually("three uploads are running", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 3 })
	numbers(admin.want(200, "GET", at, nil), held)
	for _, method := range []string{"GET", "POST"} {
		target := at + map[string]string{"POST": "/end"}[method]
		owner.refused(403, "instance_admin_required", method, target, nil)
		in.visitor().refused(401, "unauthenticated", method, target, nil)
		admin.refused(404, "not_found", method, strings.Replace(target, owner.org, "018f0000-0000-7000-8000-000000000000", 1), nil)
		admin.refused(404, "not_found", method, strings.Replace(target, owner.org, "acme", 1), nil)
	}
	in.exec(`UPDATE sessions SET created_at = created_at - interval '61 minutes' WHERE user_id = $1`, admin.userID)
	admin.refused(403, "recent_sign_in_required", "POST", at+"/end", nil)
	in.exec(`UPDATE sessions SET created_at = created_at + interval '61 minutes' WHERE user_id = $1`, admin.userID)
	numbers(admin.want(200, "POST", at+"/end", nil), held)
	numbers(admin.want(200, "GET", at, nil), nothing)
	for code, upload := range map[string]sending{"upload_ended_by_operator": browser, "403 S3 AccessDenied": inS3} {
		if r, stopped := upload.drip(later(3 * time.Second)); !stopped || !r.stopped(code) || !strings.Contains(string(r.body), "The operator of this instance ended this upload") {
			t.Errorf("an ended upload = %t %s", stopped, r.body)
		}
	}
	owner.uses(0, 0)
	event := owner.want(200, "GET", owner.within("/audit-events?action=organization.uploads_end"), nil)
	if len(event.items("data", "id")) != 1 || event.str("data.0.actor.name") != "Instance operator" || event.value("data.0.metadata.uploads") != 2.0 || event.value("data.0.ip") != nil {
		t.Errorf("event = %s", event.body)
	}
	if actor := in.text(`SELECT string_agg(actor_name, ' ') FROM audit_events WHERE action = 'organization.uploads_end' AND organization_id IS NULL AND metadata::text NOT LIKE '%salaries%'`); actor != "admin" {
		t.Errorf("the log of the instance names %q", actor)
	}
	if r := other.finish(block); r.StatusCode != 201 {
		t.Errorf("the upload of another organization = %d %s", r.StatusCode, r.body)
	}
	in.adds()
}
