package confirm

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func terminal() bool    { return true }
func notTerminal() bool { return false }

// countingReader records whether anything read from it.
type countingReader struct {
	r     io.Reader
	reads int
}

func (c *countingReader) Read(p []byte) (int, error) {
	c.reads++
	return c.r.Read(p)
}

// TestPromptKeepsBufferedAnswersForLaterQuestions: two questions answered by one
// write ("y\nyes\n") both get their answer. A fresh reader per question would
// buffer the second answer away and report the second question unanswered.
func TestPromptKeepsBufferedAnswersForLaterQuestions(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("y\nyes\n"), Out: &out})
	first, err := p.Confirm("Delete broker x? [y/N] ", Lenient, false, "the delete", "pass --no-prompt")
	if err != nil || !first {
		t.Errorf(`first question answered "y" = %v, %v; want true, nil`, first, err)
	}
	second, err := p.Confirm("Purge the data? type yes: ", Strict, false, "the purge", "pass --no-prompt")
	if err != nil || !second {
		t.Errorf(`second question answered "yes" = %v, %v; want true, nil -- the answer was buffered away by the first`, second, err)
	}
}

// TestPromptSeamsBeatStdin: a Prompter given IsTerminal and In seams never
// touches os.Stdin. Here os.Stdin is a closed pipe, so any read of it would come
// back unanswered and the gate would fail.
func TestPromptSeamsBeatStdin(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	defer r.Close()
	swapStdin(t, r)

	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("y\n"), Out: &out})
	ok, err := p.Confirm("Overwrite out.cli? [y/N] ", Lenient, false, "the overwrite", "pass --no-prompt")
	if err != nil || !ok {
		t.Errorf("Confirm through the seams = %v, %v; want true, nil", ok, err)
	}
}

// TestPrompterDefaultsFromZeroOptions: an empty Options and a nil *Prompter both
// fall back to stdin and stderr without panicking.
func TestPrompterDefaultsFromZeroOptions(t *testing.T) {
	for name, p := range map[string]*Prompter{"zero options": New(Options{}), "nil prompter": nil} {
		_ = p.Terminal() // the real stdin's answer is host-shaped; only "no panic" is asserted
		if p.out() != os.Stderr {
			t.Errorf("%s: questions go to %v, want os.Stderr", name, p.out())
		}
		if p.in() == nil {
			t.Errorf("%s: no reader", name)
		}
	}
	p := New(Options{})
	if p.in() != p.in() {
		t.Error("a Prompter built a second reader; it must keep one per run")
	}
	var calls int
	q := New(Options{IsTerminal: func() bool { calls++; return false }})
	if q.Terminal() || calls != 1 {
		t.Errorf("Terminal() with a seam = %v after %d calls, want false after 1", q.Terminal(), calls)
	}
}

// TestConfirmApprovedSkipsEverything: an approval the tool already holds confirms without
// probing the terminal, asking or reading.
func TestConfirmApprovedSkipsEverything(t *testing.T) {
	in := &countingReader{r: strings.NewReader("n\n")}
	var out strings.Builder
	p := New(Options{
		IsTerminal: func() bool { t.Error("the terminal was probed when approved"); return true },
		In:         in,
		Out:        &out,
	})
	ok, err := p.Confirm("Delete? ", Strict, true, "the delete", "pass --x")
	if err != nil || !ok {
		t.Errorf("Confirm(approved) = %v, %v; want true, nil", ok, err)
	}
	if in.reads != 0 || out.Len() != 0 {
		t.Errorf("Confirm(approved) read %d times and wrote %q, want nothing", in.reads, out.String())
	}
}

// TestConfirmTerminalMatrix: on a terminal each reply gives its answer, with no error,
// and the question is written exactly once; a decline is (false, nil).
func TestConfirmTerminalMatrix(t *testing.T) {
	for _, tc := range []struct {
		form  Form
		reply string
		want  bool
	}{
		{Lenient, "y\n", true}, {Lenient, "yes\n", true},
		{Lenient, "n\n", false}, {Lenient, "\n", false},
		{Strict, "yes\n", true}, {Strict, "y\n", false},
	} {
		var out strings.Builder
		p := New(Options{IsTerminal: terminal, In: strings.NewReader(tc.reply), Out: &out})
		ok, err := p.Confirm("Q? ", tc.form, false, "x", "pass --x")
		if err != nil || ok != tc.want {
			t.Errorf("form %d reply %q: Confirm = %v, %v; want %v, nil", tc.form, tc.reply, ok, err, tc.want)
		}
		if out.String() != "Q? " {
			t.Errorf("form %d reply %q: wrote %q, want the question once", tc.form, tc.reply, out.String())
		}
	}
}

// TestConfirmNonTerminalNamesTheWayOut: no terminal and no approval fails at once, naming
// the tool's own way out, and the piped answer is never read.
func TestConfirmNonTerminalNamesTheWayOut(t *testing.T) {
	in := &countingReader{r: strings.NewReader("y\n")}
	var out strings.Builder
	p := New(Options{IsTerminal: notTerminal, In: in, Out: &out})
	ok, err := p.Confirm("Delete namespace? ", Lenient, false, "the namespace removal",
		"pass --no-prompt --delete-namespace")
	if ok {
		t.Error("Confirm on a non-terminal confirmed")
	}
	const want = "confirming the namespace removal interactively: stdin is not a terminal, so this " +
		"prompt cannot be answered interactively; pass --no-prompt --delete-namespace instead"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if !errors.Is(err, ErrNotTerminal) {
		t.Error("the error does not carry ErrNotTerminal")
	}
	if in.reads != 0 || out.Len() != 0 {
		t.Errorf("Confirm read %d times and wrote %q on a non-terminal, want nothing", in.reads, out.String())
	}
}

// TestConfirmUnansweredOnTerminalErrors: Ctrl-D at the question is an error naming the
// way out, not a silent decline.
func TestConfirmUnansweredOnTerminalErrors(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader(""), Out: &out})
	ok, err := p.Confirm("Q? ", Lenient, false, "the teardown", "name the namespaces in the env file")
	if ok {
		t.Error("an unanswered Confirm confirmed")
	}
	const want = "confirming the teardown interactively: reading input: EOF; " +
		"name the namespaces in the env file instead"
	if err == nil || err.Error() != want || !errors.Is(err, io.EOF) {
		t.Errorf("err = %v, want %q wrapping io.EOF", err, want)
	}
	if out.String() != "Q? \n" {
		t.Errorf("wrote %q, want the question and a newline", out.String())
	}
}

// TestAskNonTerminalNeverWrites: Ask and ReadLine refuse a non-terminal before
// writing the question or reading the answer.
func TestAskNonTerminalNeverWrites(t *testing.T) {
	in := &countingReader{r: strings.NewReader("yes\n")}
	var out strings.Builder
	p := New(Options{IsTerminal: notTerminal, In: in, Out: &out})
	for _, f := range []Form{Lenient, Strict} {
		if yes, answered, err := p.Ask("Q? ", f); yes || answered || !errors.Is(err, ErrNotTerminal) {
			t.Errorf("Ask form %d = %v, %v, %v; want false, false, ErrNotTerminal", f, yes, answered, err)
		}
	}
	if text, answered, err := p.ReadLine("Q? "); text != "" || answered || !errors.Is(err, ErrNotTerminal) {
		t.Errorf("ReadLine = %q, %v, %v; want empty, false, ErrNotTerminal", text, answered, err)
	}
	if in.reads != 0 || out.Len() != 0 {
		t.Errorf("read %d times and wrote %q, want nothing", in.reads, out.String())
	}
}

// TestAskUnansweredIsNotAnError: Ask reports end of input as unanswered and
// leaves the wording to the caller; a last line without a newline still answers.
func TestAskUnansweredIsNotAnError(t *testing.T) {
	p := New(Options{IsTerminal: terminal, In: strings.NewReader(""), Out: io.Discard})
	if yes, answered, err := p.Ask("Q? ", Lenient); yes || answered || err != nil {
		t.Errorf("Ask at end of input = %v, %v, %v; want false, false, nil", yes, answered, err)
	}
	p = New(Options{IsTerminal: terminal, In: strings.NewReader("y"), Out: io.Discard})
	if yes, answered, err := p.Ask("Q? ", Lenient); !yes || !answered || err != nil {
		t.Errorf("Ask with \"y\" and no newline = %v, %v, %v; want true, true, nil", yes, answered, err)
	}
}

// TestReadLineReturnsTrimmedText: a free-text answer, such as a menu choice,
// comes back trimmed.
func TestReadLineReturnsTrimmedText(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("  2 \n"), Out: &out})
	text, answered, err := p.ReadLine("Choose [1-3]: ")
	if text != "2" || !answered || err != nil {
		t.Errorf("ReadLine = %q, %v, %v; want \"2\", true, nil", text, answered, err)
	}
	if out.String() != "Choose [1-3]: " {
		t.Errorf("wrote %q, want the prompt", out.String())
	}
}

// TestAskNameMatchesOnlyTheExactName: the typed name must equal the wanted one byte for
// byte, case included; white space around the reply is trimmed and an empty want never
// matches, even an empty reply.
func TestAskNameMatchesOnlyTheExactName(t *testing.T) {
	for _, c := range []struct {
		name, in, want string
		matched        bool
	}{
		{"exact", "demo\n", "demo", true},
		{"case differs", "Demo\n", "demo", false},
		{"surrounding white space", "  demo \t\n", "demo", true},
		{"another name", "demo2\n", "demo", false},
		{"empty reply", "\n", "demo", false},
		{"empty want and empty reply", "\n", "", false},
		{"empty want", "demo\n", "", false},
		{"no newline at the end", "demo", "demo", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var out strings.Builder
			p := New(Options{IsTerminal: terminal, In: strings.NewReader(c.in), Out: &out})
			matched, err := p.AskName("Type the namespace: ", c.want)
			if matched != c.matched || err != nil {
				t.Errorf("AskName = %v, %v; want %v, nil", matched, err, c.matched)
			}
			if out.String() != "Type the namespace: " {
				t.Errorf("wrote %q, want the prompt", out.String())
			}
		})
	}
}

// TestAskNameOnANonTerminalNeitherWritesNorReads: no terminal is ErrNotTerminal, with
// no prompt written and nothing read.
func TestAskNameOnANonTerminalNeitherWritesNorReads(t *testing.T) {
	var out strings.Builder
	in := &countingReader{r: strings.NewReader("demo\n")}
	p := New(Options{IsTerminal: notTerminal, In: in, Out: &out})
	matched, err := p.AskName("Type the namespace: ", "demo")
	if matched || !errors.Is(err, ErrNotTerminal) {
		t.Errorf("AskName = %v, %v; want false, ErrNotTerminal", matched, err)
	}
	if out.Len() != 0 || in.reads != 0 {
		t.Errorf("wrote %q and read %d times, want neither", out.String(), in.reads)
	}
}

// TestAskNameEndOfInputIsUnanswered: input that ends before a reply is (false,
// ErrNoReply), and the next message starts on a new line.
func TestAskNameEndOfInputIsUnanswered(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader(""), Out: &out})
	matched, err := p.AskName("Type the namespace: ", "demo")
	if matched || !errors.Is(err, ErrNoReply) {
		t.Errorf("AskName at end of input = %v, %v; want false, ErrNoReply", matched, err)
	}
	if out.String() != "Type the namespace: \n" {
		t.Errorf("wrote %q, want the prompt and a newline", out.String())
	}
}

// TestAskNameFollowsAnAskOnTheSameInput: one write answers both questions, because AskName
// reads through the run's one buffered reader.
func TestAskNameFollowsAnAskOnTheSameInput(t *testing.T) {
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("yes\ndemo\n"), Out: io.Discard})
	if yes, answered, err := p.Ask("Delete? ", Strict); !yes || !answered || err != nil {
		t.Fatalf("Ask = %v, %v, %v; want true, true, nil", yes, answered, err)
	}
	matched, err := p.AskName("Type the namespace: ", "demo")
	if !matched || err != nil {
		t.Errorf("AskName after Ask = %v, %v; want true, nil -- the answer was buffered away",
			matched, err)
	}
}

// TestNoPromptName: the bare name both tools register is the word without dashes.
func TestNoPromptName(t *testing.T) {
	if NoPromptName != "no-prompt" {
		t.Errorf("NoPromptName = %q, want %q", NoPromptName, "no-prompt")
	}
}

// chooseMenu is what Choose writes for a heading and two choices.
const chooseMenu = "Pick a platform:\n  1) docker\n  2) podman\nChoose [1-2]: "

// countWrites counts Write calls, to pin that the menu goes out in one.
type countWrites struct {
	n   int
	buf strings.Builder
}

func (c *countWrites) Write(p []byte) (int, error) {
	c.n++
	return c.buf.Write(p)
}

// TestChooseWritesTheMenuInOneWrite: the heading, the numbered lines and the prompt.
func TestChooseWritesTheMenuInOneWrite(t *testing.T) {
	var out countWrites
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("1\n"), Out: &out})
	if _, err := p.Choose("Pick a platform:", []string{"docker", "podman"}); err != nil {
		t.Fatal(err)
	}
	if out.n != 1 || out.buf.String() != chooseMenu {
		t.Errorf("wrote %d times: %q; want one write of %q", out.n, out.buf.String(), chooseMenu)
	}
}

// TestChooseWithoutAHeadingWritesNoHeadingLine, and one choice reads "[1-1]".
func TestChooseWithoutAHeadingWritesNoHeadingLine(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("1\n"), Out: &out})
	if _, err := p.Choose("", []string{"docker"}); err != nil {
		t.Fatal(err)
	}
	if want := "  1) docker\nChoose [1-1]: "; out.String() != want {
		t.Errorf("wrote %q, want %q", out.String(), want)
	}
}

// TestChooseReturnsTheZeroBasedIndex: a good reply, with spaces around it.
func TestChooseReturnsTheZeroBasedIndex(t *testing.T) {
	for reply, want := range map[string]int{"1": 0, " 2 ": 1, "3": 2} {
		p := New(Options{IsTerminal: terminal, In: strings.NewReader(reply + "\n"), Out: io.Discard})
		idx, err := p.Choose("h", []string{"a", "b", "c"})
		if idx != want || err != nil {
			t.Errorf("reply %q = %d, %v; want %d, nil", reply, idx, err, want)
		}
	}
}

// TestChooseRefusesAReplyThatIsNotAChoice: 0, N+1, a word and an empty reply are a
// *ChoiceError carrying the reply and the count, .
func TestChooseRefusesAReplyThatIsNotAChoice(t *testing.T) {
	for _, c := range []struct{ reply, want string }{
		{"0", `"0" is not a choice: enter a number from 1 to 2`},
		{"3", `"3" is not a choice: enter a number from 1 to 2`},
		{"docker", `"docker" is not a choice: enter a number from 1 to 2`},
		{"", `"" is not a choice: enter a number from 1 to 2`},
	} {
		p := New(Options{IsTerminal: terminal, In: strings.NewReader(c.reply + "\n"), Out: io.Discard})
		_, err := p.Choose("h", []string{"a", "b"})
		var ce *ChoiceError
		if !errors.As(err, &ce) || ce.Reply != c.reply || ce.Count != 2 || err.Error() != c.want {
			t.Errorf("reply %q = %v; want a *ChoiceError %q", c.reply, err, c.want)
		}
	}
}

// TestChooseEndOfInputIsUnanswered: (0, ErrNoReply), and the next message starts on a
// new line.
func TestChooseEndOfInputIsUnanswered(t *testing.T) {
	var out strings.Builder
	p := New(Options{IsTerminal: terminal, In: strings.NewReader(""), Out: &out})
	idx, err := p.Choose("Pick a platform:", []string{"docker", "podman"})
	if idx != 0 || !errors.Is(err, ErrNoReply) {
		t.Errorf("Choose at end of input = %d, %v; want 0, ErrNoReply", idx, err)
	}
	if out.String() != chooseMenu+"\n" {
		t.Errorf("wrote %q, want the menu and a newline", out.String())
	}
}

// TestChooseOnANonTerminalNeitherWritesNorReads: ErrNotTerminal.
func TestChooseOnANonTerminalNeitherWritesNorReads(t *testing.T) {
	var out strings.Builder
	in := &countingReader{r: strings.NewReader("1\n")}
	p := New(Options{IsTerminal: notTerminal, In: in, Out: &out})
	_, err := p.Choose("h", []string{"a", "b"})
	if !errors.Is(err, ErrNotTerminal) {
		t.Errorf("Choose = %v; want ErrNotTerminal", err)
	}
	if out.Len() != 0 || in.reads != 0 {
		t.Errorf("wrote %q and read %d times, want neither", out.String(), in.reads)
	}
}

// TestChooseWithNoChoicesIsAnErrorBeforeAnything: nothing is written or read, even off a
// terminal, because the call itself is wrong.
func TestChooseWithNoChoicesIsAnErrorBeforeAnything(t *testing.T) {
	var out strings.Builder
	in := &countingReader{r: strings.NewReader("1\n")}
	p := New(Options{IsTerminal: notTerminal, In: in, Out: &out})
	_, err := p.Choose("h", nil)
	if err == nil || errors.Is(err, ErrNotTerminal) ||
		!strings.HasPrefix(err.Error(), "confirm: Choose needs at least one choice") {
		t.Errorf("Choose with no choices = %v; want an error naming the missing choices", err)
	}
	if out.Len() != 0 || in.reads != 0 {
		t.Errorf("wrote %q and read %d times, want neither", out.String(), in.reads)
	}
}

// TestChooseFollowsAnAskOnTheSameInput: one write answers both, because Choose reads
// through the run's one buffered reader.
func TestChooseFollowsAnAskOnTheSameInput(t *testing.T) {
	p := New(Options{IsTerminal: terminal, In: strings.NewReader("yes\n2\n"), Out: io.Discard})
	if yes, answered, err := p.Ask("Go on? ", Strict); !yes || !answered || err != nil {
		t.Fatalf("Ask = %v, %v, %v; want true, true, nil", yes, answered, err)
	}
	idx, err := p.Choose("h", []string{"a", "b"})
	if idx != 1 || err != nil {
		t.Errorf("Choose after Ask = %d, %v; want 1, nil -- the answer was buffered away", idx, err)
	}
}

// TestChoiceErrorIsFoundThroughWrapping: errors.As sees a wrapped *ChoiceError.
func TestChoiceErrorIsFoundThroughWrapping(t *testing.T) {
	var ce *ChoiceError
	if !errors.As(fmt.Errorf("platform: %w", &ChoiceError{Reply: "9", Count: 3}), &ce) || ce.Count != 3 {
		t.Error("errors.As missed a wrapped *ChoiceError")
	}
}

// TestErrNotTerminalFromEveryProducer: every producer's error matches ErrNotTerminal under
// errors.Is, also when wrapped, and its text is pinned.
func TestErrNotTerminalFromEveryProducer(t *testing.T) {
	p := New(Options{IsTerminal: notTerminal, In: strings.NewReader("y\n"), Out: &strings.Builder{}})
	_, _, askErr := p.Ask("Q? ", Lenient)
	_, _, lineErr := p.ReadLine("Q? ")
	_, nameErr := p.AskName("Q? ", "x")
	_, chooseErr := p.Choose("h", []string{"a"})
	_, confirmErr := p.Confirm("Q? ", Lenient, false, "the thing", "pass --yes")
	for name, err := range map[string]error{"Ask": askErr, "ReadLine": lineErr, "AskName": nameErr,
		"Choose": chooseErr, "Confirm": confirmErr, "wrapped": fmt.Errorf("remove: %w", ErrNotTerminal)} {
		if !errors.Is(err, ErrNotTerminal) {
			t.Errorf("%s: %v does not match ErrNotTerminal", name, err)
		}
	}
	for _, err := range []error{nil, errors.New("other"), ErrNoReply} {
		if errors.Is(err, ErrNotTerminal) {
			t.Errorf("errors.Is(%v, ErrNotTerminal) = true", err)
		}
	}
	const text = "stdin is not a terminal, so this prompt cannot be answered interactively"
	if ErrNotTerminal.Error() != text {
		t.Errorf("ErrNotTerminal = %q, want %q", ErrNotTerminal, text)
	}
}

// TestErrNoReplyText: ErrNoReply reads "reading input: EOF", wraps io.EOF, and Confirm's
// error matches it.
func TestErrNoReplyText(t *testing.T) {
	if !errors.Is(ErrNoReply, io.EOF) || ErrNoReply.Error() != "reading input: EOF" {
		t.Errorf("ErrNoReply = %v, want \"reading input: EOF\" wrapping io.EOF", ErrNoReply)
	}
	p := New(Options{IsTerminal: terminal, In: strings.NewReader(""), Out: &strings.Builder{}})
	if _, err := p.Confirm("Q? ", Lenient, false, "the thing", "pass --yes"); !errors.Is(err, ErrNoReply) {
		t.Errorf("Confirm at end of input = %v, want it to match ErrNoReply", err)
	}
}

// TestAskRefusesAnUnknownForm: a Form that is neither Lenient nor Strict is an error before
// anything is written or read, on a terminal or off one.
func TestAskRefusesAnUnknownForm(t *testing.T) {
	for _, isTerm := range []func() bool{terminal, notTerminal} {
		in := &countingReader{r: strings.NewReader("yes\n")}
		var out strings.Builder
		p := New(Options{IsTerminal: isTerm, In: in, Out: &out})
		yes, answered, err := p.Ask("Q? ", Form(7))
		if yes || answered || err == nil || errors.Is(err, ErrNotTerminal) ||
			!strings.Contains(err.Error(), "unknown Form 7") {
			t.Errorf("Ask with Form 7 = %v, %v, %v; want an error naming the Form", yes, answered, err)
		}
		if in.reads != 0 || out.Len() != 0 {
			t.Errorf("read %d times and wrote %q, want nothing", in.reads, out.String())
		}
	}
}
