package commands

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/spf13/cobra"

	"github.com/gobijan/usetix-cli/internal/api"
	"github.com/gobijan/usetix-cli/internal/appctx"
	"github.com/gobijan/usetix-cli/internal/output"
	"github.com/gobijan/usetix-cli/internal/terminal"
)

var waitlistEntryFilters = []string{"waiting", "unconfirmed", "notified"}

func newEventsWaitlist(runtime *appctx.Runtime) *cobra.Command {
	command := &cobra.Command{
		Use:   "waitlist",
		Short: "Inspect and notify an event's waitlist",
		Long: `Inspect an event's waitlist, list or remove entries, and preview or send
waitlist notifications. Each email bills against Usetix Credit at newsletter
rates.

Enable or configure automatic notices on the event itself:
  usetix events update SLUG --waitlist-enabled --waitlist-automatic=false

Personal co-organizer tokens and accounts without email marketing receive 403.`,
	}
	command.AddCommand(
		newEventWaitlistShow(runtime),
		newEventWaitlistEntries(runtime),
		newEventWaitlistRemove(runtime),
		newEventWaitlistNotify(runtime),
	)
	return command
}

func newEventWaitlistShow(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "show SLUG",
		Short:   "Show waitlist settings, subscriber counts, and next notice preview",
		Example: "  usetix events waitlist show spring-showcase",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			waitlist, err := client.GetWaitlist(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(waitlist, renderWaitlist(waitlist),
				output.WithSummary(summaryCount(waitlist.Counts.Waiting, "waiting subscriber", "waiting subscribers")))
		},
	}
}

func newEventWaitlistEntries(runtime *appctx.Runtime) *cobra.Command {
	var query api.WaitlistEntriesQuery
	var all bool
	command := &cobra.Command{
		Use:   "entries SLUG",
		Short: "List queue-ordered waitlist entries",
		Long: `List queue-ordered waitlist entries, 100 per page.

Filter with --filter waiting, unconfirmed, or notified. Use --page CURSOR to
continue or --all to fetch every page. For raw JSON via the API command, use:
  usetix api GET /api/v1/accounts/{account_id}/events/EVENT_ID/waitlist`,
		Example: `  usetix events waitlist entries spring-showcase
  usetix events waitlist entries spring-showcase --filter waiting --all`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if query.Filter != "" && !slices.Contains(waitlistEntryFilters, query.Filter) {
				return output.ErrUsage("--filter must be waiting, unconfirmed, or notified")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			var response api.WaitlistEntriesResponse
			if all {
				response, err = client.ListAllWaitlistEntries(command.Context(), args[0], query)
			} else {
				response, err = client.ListWaitlistEntries(command.Context(), args[0], query)
			}
			if err != nil {
				return NormalizeError(err)
			}
			data := any(response)
			if format := runtime.OutputFormat(); format == output.FormatIDs || format == output.FormatCount {
				data = response.Entries
			}
			return runtime.Output().OK(data, renderWaitlistEntries(response),
				output.WithSummary(summaryCount(len(response.Entries), "entry", "entries")))
		},
	}
	command.Flags().StringVar(&query.Filter, "filter", "", "filter by status: waiting, unconfirmed, or notified")
	command.Flags().StringVar(&query.Page, "page", "", "opaque next-page cursor from the previous response")
	command.Flags().BoolVar(&all, "all", false, "fetch every remaining page")
	return command
}

func newEventWaitlistRemove(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "remove SLUG ENTRY_ID",
		Short:   "Remove a waitlist entry (preserves customer and newsletter consent)",
		Example: "  usetix events waitlist remove spring-showcase 418 --yes",
		Args:    cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, args []string) error {
			entryID, err := strconv.ParseInt(args[1], 10, 64)
			if err != nil || entryID < 1 {
				return output.ErrUsage("ENTRY_ID must be a positive integer")
			}
			if !yes {
				return output.ErrUsageHint("removing a waitlist entry requires explicit confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			if err := client.DeleteWaitlistEntry(command.Context(), args[0], entryID); err != nil {
				return NormalizeError(err)
			}
			result := map[string]any{"event_slug": args[0], "entry_id": entryID, "removed": true}
			return runtime.Output().OK(result, renderSimpleAction(fmt.Sprintf("Removed waitlist entry %d from %s", entryID, args[0])),
				output.WithSummary("Waitlist entry removed"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm removing the waitlist entry")
	return command
}

func newEventWaitlistNotify(runtime *appctx.Runtime) *cobra.Command {
	var recipients int
	var previewID string
	var yes bool
	command := &cobra.Command{
		Use:   "notify SLUG",
		Short: "Preview or send a waitlist notification to waiting subscribers",
		Long: `Without --yes, previews how many waiting subscribers would be notified, the
Usetix Credit cost, available credit, and any blocker without sending emails.

With --yes, sends the notification to the next subscribers. Pass --recipients to
override the suggested batch size, and optionally --preview-id from a prior
preview to fail with 409 if the waitlist changed in between.`,
		Example: `  usetix events waitlist notify spring-showcase            # previews cost; sends nothing
  usetix events waitlist notify spring-showcase --yes
  usetix events waitlist notify spring-showcase --recipients 10 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			if command.Flags().Changed("recipients") && recipients < 1 {
				return output.ErrUsage("--recipients must be a positive integer")
			}
			previewID = strings.TrimSpace(previewID)
			if previewID != "" && !yes {
				return output.ErrUsage("--preview-id is only used when sending with --yes")
			}
			if previewID != "" && !command.Flags().Changed("recipients") {
				return output.ErrUsage("--preview-id requires --recipients matching the preview")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			if !yes {
				preview, err := client.PreviewWaitlistNotice(command.Context(), args[0], recipients)
				if err != nil {
					return NormalizeError(err)
				}
				return output.ErrUsageHint("sending a waitlist notice bills Usetix Credit and requires confirmation",
					waitlistNoticeHint(preview))
			}
			sendCount := recipients
			sendPreviewID := previewID
			if sendPreviewID == "" {
				preview, err := client.PreviewWaitlistNotice(command.Context(), args[0], recipients)
				if err != nil {
					return NormalizeError(err)
				}
				if preview.Blocker != nil && *preview.Blocker != "" {
					return output.ErrUsageHint("waitlist notice cannot be sent: "+terminal.SanitizeLine(*preview.Blocker),
						waitlistNoticeHint(preview))
				}
				if preview.PreviewID == nil || *preview.PreviewID == "" {
					return output.ErrUsage("server did not return a preview_id for this waitlist notice")
				}
				sendCount = preview.Count
				sendPreviewID = *preview.PreviewID
			}
			campaign, location, err := client.SendWaitlistNotice(command.Context(), args[0], sendCount, sendPreviewID)
			if err != nil {
				return NormalizeError(err)
			}
			options := []output.ResponseOption{
				output.WithSummary(fmt.Sprintf("Waitlist notice queued for %s", summaryCount(sendCount, "subscriber", "subscribers"))),
			}
			if location != "" {
				options = append(options, output.WithMeta("location", location))
			}
			return runtime.Output().OK(campaign,
				renderSimpleAction(fmt.Sprintf("Queued waitlist notice for %s on %s", summaryCount(sendCount, "subscriber", "subscribers"), args[0])),
				options...)
		},
	}
	command.Flags().IntVar(&recipients, "recipients", 0, "number of waiting subscribers to notify (omit for suggested count)")
	command.Flags().StringVar(&previewID, "preview-id", "", "preview_id from a previous preview (requires --recipients and --yes)")
	command.Flags().BoolVar(&yes, "yes", false, "confirm sending the waitlist notice and billing Usetix Credit")
	return command
}

func waitlistNoticeHint(preview api.WaitlistNoticePreview) string {
	parts := []string{
		fmt.Sprintf("Would notify %s (%s)", summaryCount(preview.Count, "subscriber", "subscribers"), terminal.SanitizeLine(preview.WaitingFor)),
	}
	if preview.Cost != nil {
		parts = append(parts, fmt.Sprintf("cost %s %s", preview.Cost.Amount, preview.Cost.Currency))
	}
	if preview.AvailableCredit != nil {
		parts = append(parts, fmt.Sprintf("available credit %s %s", preview.AvailableCredit.Amount, preview.AvailableCredit.Currency))
	}
	if preview.Blocker != nil && *preview.Blocker != "" {
		return strings.Join(parts, " · ") + ". Blocked by: " + terminal.SanitizeLine(*preview.Blocker) + "."
	}
	return strings.Join(parts, " · ") + ". Re-run with --yes to send."
}

func renderWaitlist(waitlist api.Waitlist) output.StyledRenderer {
	return func(destination io.Writer) error {
		title := lipgloss.NewStyle().Bold(true).Render(terminal.SanitizeLine(waitlist.Event.Title))
		if _, err := fmt.Fprintf(destination, "%s (%s) · waitlist\n", title, terminal.SanitizeLine(waitlist.Event.Slug)); err != nil {
			return err
		}
		enabled := "off"
		if waitlist.Enabled {
			enabled = "on"
		}
		mode := "manual"
		if waitlist.Automatic {
			mode = "automatic"
		}
		openFor := "closed"
		if waitlist.OpenFor != nil && *waitlist.OpenFor != "" {
			openFor = terminal.SanitizeLine(*waitlist.OpenFor)
		}
		lines := []string{
			"  Enabled     " + enabled + " (" + mode + ")",
			"  Open for    " + openFor,
			fmt.Sprintf("  Counts      %d waiting · %d unconfirmed · %d notified",
				waitlist.Counts.Waiting, waitlist.Counts.Unconfirmed, waitlist.Counts.Notified),
		}
		if waitlist.NextNotice != nil {
			notice := waitlist.NextNotice
			summary := fmt.Sprintf("%d (%s)", notice.Count, terminal.SanitizeLine(notice.WaitingFor))
			if notice.Cost != nil {
				summary += fmt.Sprintf(" · cost %s %s", notice.Cost.Amount, notice.Cost.Currency)
			}
			if notice.AvailableCredit != nil {
				summary += fmt.Sprintf(" · credit %s %s", notice.AvailableCredit.Amount, notice.AvailableCredit.Currency)
			}
			if notice.Blocker != nil && *notice.Blocker != "" {
				summary += " · blocked: " + terminal.SanitizeLine(*notice.Blocker)
			}
			lines = append(lines, "  Next notice "+summary)
		}
		for _, line := range lines {
			if _, err := fmt.Fprintln(destination, line); err != nil {
				return err
			}
		}
		return nil
	}
}

func renderWaitlistEntries(response api.WaitlistEntriesResponse) output.StyledRenderer {
	return func(destination io.Writer) error {
		if len(response.Entries) == 0 {
			_, err := fmt.Fprintln(destination, "No waitlist entries.")
			return err
		}
		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
		view := table.New().
			Headers("ID", "EMAIL", "STATUS", "WAITING FOR", "JOINED", "NOTIFIED").
			Border(lipgloss.HiddenBorder()).
			BorderTop(false).
			BorderBottom(false).
			BorderLeft(false).
			BorderRight(false).
			BorderHeader(false).
			BorderColumn(false).
			StyleFunc(func(row, _ int) lipgloss.Style {
				style := lipgloss.NewStyle().PaddingRight(2)
				if row == table.HeaderRow {
					return style.Inherit(header)
				}
				return style
			})
		for _, entry := range response.Entries {
			notified := "—"
			if entry.NotifiedAt != nil && *entry.NotifiedAt != "" {
				notified = terminal.SanitizeLine(*entry.NotifiedAt)
			}
			view.Row(
				strconv.FormatInt(entry.ID, 10),
				terminal.SanitizeLine(entry.Email),
				terminal.SanitizeLine(entry.Status),
				terminal.SanitizeLine(entry.WaitingFor),
				terminal.SanitizeLine(entry.JoinedAt),
				notified,
			)
		}
		if _, err := fmt.Fprintln(destination, view.String()); err != nil {
			return err
		}
		if response.NextPage != nil && *response.NextPage != "" {
			_, err := fmt.Fprintf(destination, "\nContinue with --page %s or use --all.\n", terminal.SanitizeLine(*response.NextPage))
			return err
		}
		return nil
	}
}
