package commands

import (
	"encoding/json"
	"fmt"
	"io"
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

func NewWebhooks(runtime *appctx.Runtime) *cobra.Command {
	command := &cobra.Command{
		Use:   "webhooks",
		Short: "Manage webhooks, trigger samples, and deliveries",
		Long: `Manage outbound webhooks, inspect recent trigger samples, view delivery
history, and redeliver failed attempts.

Account tokens manage account webhooks. Personal co-organizer tokens only
manage their own membership's webhooks, scoped automatically to assigned
events. Webhook URLs are immutable; create a new webhook to change a URL.`,
	}
	command.AddCommand(
		newWebhooksList(runtime),
		newWebhooksShow(runtime),
		newWebhooksCreate(runtime),
		newWebhooksUpdate(runtime),
		newWebhooksActivate(runtime),
		newWebhooksDelete(runtime),
		newWebhooksEvents(runtime),
		newWebhooksDeliveries(runtime),
		newWebhooksRedeliver(runtime),
	)
	return command
}

func newWebhooksList(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List webhooks",
		Example: "  usetix webhooks list",
		Args:    cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			client, target, err := runtime.APIClient()
			if err != nil {
				return err
			}
			response, err := client.ListWebhooks(command.Context())
			if err != nil {
				return NormalizeError(err)
			}
			data := any(response)
			if format := runtime.OutputFormat(); format == output.FormatIDs || format == output.FormatCount {
				data = response.Webhooks
			}
			return runtime.Output().OK(data, renderWebhooks(response.Webhooks),
				output.WithSummary(summaryCount(len(response.Webhooks), "webhook", "webhooks")),
				output.WithNotice(profileNotice(target)))
		},
	}
}

func newWebhooksShow(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "show ID",
		Short:   "Show a webhook, including its signing secret",
		Example: "  usetix webhooks show 42",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			id, err := parseWebhookID("ID", args[0])
			if err != nil {
				return err
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			webhook, err := client.GetWebhook(command.Context(), id)
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(webhook, renderWebhookDetail(webhook), output.WithSummary(webhook.Name))
		},
	}
}

func newWebhooksCreate(runtime *appctx.Runtime) *cobra.Command {
	var name string
	var endpointURL string
	var actions []string
	command := &cobra.Command{
		Use:   "create",
		Short: "Create a webhook",
		Long: `Create an outbound webhook pointing to a public HTTP/HTTPS URL.

URLs are immutable after creation. Pass one or more --action values (repeat the
flag or separate with commas).`,
		Example: `  usetix webhooks create --name "CRM updates" --url https://example.com/usetix \
    --action order.paid --action ticket.redeemed`,
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			name = strings.TrimSpace(name)
			endpointURL = strings.TrimSpace(endpointURL)
			cleanedActions := cleanWebhookActions(actions)
			if name == "" {
				return output.ErrUsage("--name is required")
			}
			if endpointURL == "" {
				return output.ErrUsage("--url is required")
			}
			if len(cleanedActions) == 0 {
				return output.ErrUsage("--action requires at least one webhook action, for example order.paid")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			attributes := map[string]any{
				"name":               name,
				"url":                endpointURL,
				"subscribed_actions": cleanedActions,
			}
			webhook, location, err := client.CreateWebhook(command.Context(), attributes)
			if err != nil {
				return NormalizeError(err)
			}
			options := []output.ResponseOption{output.WithSummary("Webhook created")}
			if location != "" {
				options = append(options, output.WithMeta("location", location))
			}
			return runtime.Output().OK(webhook, renderWebhookAction("Created", webhook), options...)
		},
	}
	command.Flags().StringVar(&name, "name", "", "webhook name")
	command.Flags().StringVar(&endpointURL, "url", "", "public HTTP/HTTPS target URL (immutable)")
	command.Flags().StringSliceVar(&actions, "action", nil, "subscribed action (repeat or separate with commas)")
	_ = command.MarkFlagRequired("name")
	_ = command.MarkFlagRequired("url")
	_ = command.MarkFlagRequired("action")
	return command
}

func newWebhooksUpdate(runtime *appctx.Runtime) *cobra.Command {
	var name string
	var actions []string
	var pause bool
	command := &cobra.Command{
		Use:   "update ID",
		Short: "Update a webhook's name or subscribed actions",
		Long: `Update a webhook's name or subscribed actions.

Passing --pause sets subscribed_actions to an empty list, pausing deliveries
until you subscribe to actions again.`,
		Example: `  usetix webhooks update 42 --name "Orders CRM"
  usetix webhooks update 42 --action order.paid,order.refunded
  usetix webhooks update 42 --pause`,
		Args: cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			id, err := parseWebhookID("ID", args[0])
			if err != nil {
				return err
			}
			if pause && command.Flags().Changed("action") {
				return output.ErrUsage("--pause and --action cannot be combined")
			}
			attributes := map[string]any{}
			if command.Flags().Changed("name") {
				trimmed := strings.TrimSpace(name)
				if trimmed == "" {
					return output.ErrUsage("--name cannot be blank")
				}
				attributes["name"] = trimmed
			}
			if pause {
				attributes["subscribed_actions"] = []string{}
			} else if command.Flags().Changed("action") {
				cleaned := cleanWebhookActions(actions)
				if len(cleaned) == 0 {
					return output.ErrUsage("--action cannot be empty; use --pause to stop deliveries")
				}
				attributes["subscribed_actions"] = cleaned
			}
			if len(attributes) == 0 {
				return output.ErrUsageHint("no attributes to update", "Pass --name, --action, or --pause")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			webhook, err := client.UpdateWebhook(command.Context(), id, attributes)
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(webhook, renderWebhookAction("Updated", webhook), output.WithSummary("Webhook updated"))
		},
	}
	command.Flags().StringVar(&name, "name", "", "webhook name")
	command.Flags().StringSliceVar(&actions, "action", nil, "replace subscribed actions (repeat or separate with commas)")
	command.Flags().BoolVar(&pause, "pause", false, "clear subscribed actions to pause deliveries")
	return command
}

func newWebhooksActivate(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "activate ID",
		Short:   "Reactivate a deactivated webhook",
		Example: "  usetix webhooks activate 42",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			id, err := parseWebhookID("ID", args[0])
			if err != nil {
				return err
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			webhook, err := client.ActivateWebhook(command.Context(), id)
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(webhook, renderWebhookAction("Activated", webhook), output.WithSummary("Webhook activated"))
		},
	}
}

func newWebhooksDelete(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "delete ID",
		Short:   "Delete a webhook",
		Example: "  usetix webhooks delete 42 --yes",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			id, err := parseWebhookID("ID", args[0])
			if err != nil {
				return err
			}
			if !yes {
				return output.ErrUsageHint("deleting a webhook requires explicit confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			if err := client.DeleteWebhook(command.Context(), id); err != nil {
				return NormalizeError(err)
			}
			result := map[string]any{"id": id, "deleted": true}
			return runtime.Output().OK(result, renderSimpleAction(fmt.Sprintf("Deleted webhook %d", id)),
				output.WithSummary("Webhook deleted"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm webhook deletion")
	return command
}

func newWebhooksEvents(runtime *appctx.Runtime) *cobra.Command {
	var actionName string
	var eventSlug string
	command := &cobra.Command{
		Use:   "events",
		Short: "Fetch recent trigger sample payloads for a webhook action",
		Long:  "Return up to 25 recent live-serialized sample payloads for a webhook action, optionally filtered to one event.",
		Example: `  usetix webhooks events --action order.paid
  usetix webhooks events --action ticket.redeemed --event spring-showcase --json`,
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			actionName = strings.TrimSpace(actionName)
			if actionName == "" {
				return output.ErrUsage("--action is required, for example order.paid")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			response, err := client.ListWebhookEvents(command.Context(), actionName, strings.TrimSpace(eventSlug))
			if err != nil {
				return NormalizeError(err)
			}
			data := any(response)
			if runtime.OutputFormat() == output.FormatCount {
				data = response.Events
			}
			return runtime.Output().OK(data, renderWebhookEvents(actionName, response.Events),
				output.WithSummary(summaryCount(len(response.Events), "sample event", "sample events")))
		},
	}
	command.Flags().StringVar(&actionName, "action", "", "webhook action name, for example order.paid")
	command.Flags().StringVar(&eventSlug, "event", "", "optional event slug filter")
	_ = command.MarkFlagRequired("action")
	return command
}

func newWebhooksDeliveries(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "deliveries ID",
		Short:   "List the latest 100 deliveries for a webhook",
		Example: "  usetix webhooks deliveries 42",
		Args:    cobra.ExactArgs(1),
		RunE: func(command *cobra.Command, args []string) error {
			id, err := parseWebhookID("ID", args[0])
			if err != nil {
				return err
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			response, err := client.ListWebhookDeliveries(command.Context(), id)
			if err != nil {
				return NormalizeError(err)
			}
			data := any(response.Raw)
			if format := runtime.OutputFormat(); format == output.FormatIDs || format == output.FormatCount {
				data = response.Deliveries
			}
			return runtime.Output().OK(data, renderWebhookDeliveries(response.Deliveries),
				output.WithSummary(summaryCount(len(response.Deliveries), "delivery", "deliveries")))
		},
	}
}

func newWebhooksRedeliver(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "redeliver WEBHOOK_ID DELIVERY_ID",
		Short:   "Queue a redelivery for a failed webhook delivery",
		Example: "  usetix webhooks redeliver 42 901 --yes",
		Args:    cobra.ExactArgs(2),
		RunE: func(command *cobra.Command, args []string) error {
			webhookID, err := parseWebhookID("WEBHOOK_ID", args[0])
			if err != nil {
				return err
			}
			deliveryID, err := parseWebhookID("DELIVERY_ID", args[1])
			if err != nil {
				return err
			}
			if !yes {
				return output.ErrUsageHint("redelivering a webhook sends an HTTP request to the target URL and requires confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			delivery, err := client.RedeliverWebhookDelivery(command.Context(), webhookID, deliveryID)
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(delivery,
				renderSimpleAction(fmt.Sprintf("Queued redelivery for webhook %d delivery %d", webhookID, deliveryID)),
				output.WithSummary("Redelivery queued"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm queueing the redelivery")
	return command
}

func parseWebhookID(label, raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id < 1 {
		return 0, output.ErrUsage(label + " must be a positive integer")
	}
	return id, nil
}

func cleanWebhookActions(actions []string) []string {
	cleaned := make([]string, 0, len(actions))
	for _, action := range actions {
		trimmed := strings.TrimSpace(action)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}

func renderWebhooks(webhooks []api.Webhook) output.StyledRenderer {
	return func(destination io.Writer) error {
		if len(webhooks) == 0 {
			_, err := fmt.Fprintln(destination, "No webhooks configured.")
			return err
		}
		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
		view := table.New().
			Headers("ID", "STATE", "SCOPE", "NAME", "ACTIONS", "URL").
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
		for _, webhook := range webhooks {
			actions := strings.Join(webhook.SubscribedActions, ", ")
			if actions == "" {
				actions = "paused"
			}
			view.Row(
				strconv.FormatInt(webhook.ID, 10),
				webhookState(webhook),
				terminal.SanitizeLine(webhook.Scope),
				terminal.SanitizeLine(webhook.Name),
				terminal.SanitizeLine(actions),
				terminal.SanitizeLine(webhook.URL),
			)
		}
		_, err := fmt.Fprintln(destination, view.String())
		return err
	}
}

func renderWebhookDetail(webhook api.Webhook) output.StyledRenderer {
	return func(destination io.Writer) error {
		title := lipgloss.NewStyle().Bold(true).Render(terminal.SanitizeLine(webhook.Name))
		if _, err := fmt.Fprintf(destination, "%s (#%d)\n", title, webhook.ID); err != nil {
			return err
		}
		actions := strings.Join(webhook.SubscribedActions, ", ")
		if actions == "" {
			actions = "none (paused)"
		}
		lines := []string{
			"  State    " + webhookState(webhook),
			"  Scope    " + terminal.SanitizeLine(webhook.Scope),
			"  URL      " + terminal.SanitizeLine(webhook.URL),
			"  Actions  " + terminal.SanitizeLine(actions),
		}
		if webhook.SigningSecret != "" {
			lines = append(lines, "  Secret   "+terminal.SanitizeLine(webhook.SigningSecret)+" (keep secret)")
		}
		lines = append(lines,
			"  Created  "+terminal.SanitizeLine(webhook.CreatedAt),
			"  Updated  "+terminal.SanitizeLine(webhook.UpdatedAt),
		)
		for _, line := range lines {
			if _, err := fmt.Fprintln(destination, line); err != nil {
				return err
			}
		}
		return nil
	}
}

func renderWebhookAction(action string, webhook api.Webhook) output.StyledRenderer {
	return func(destination io.Writer) error {
		mark := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Green).Render("✓")
		if _, err := fmt.Fprintf(destination, "%s %s webhook #%d %s (%s)\n",
			mark, action, webhook.ID, terminal.SanitizeLine(webhook.Name), webhookState(webhook)); err != nil {
			return err
		}
		if webhook.SigningSecret != "" {
			_, err := fmt.Fprintf(destination, "  Secret  %s (keep secret)\n", terminal.SanitizeLine(webhook.SigningSecret))
			return err
		}
		return nil
	}
}

func renderWebhookEvents(actionName string, events []json.RawMessage) output.StyledRenderer {
	return func(destination io.Writer) error {
		if len(events) == 0 {
			_, err := fmt.Fprintf(destination, "No sample events for %s.\n", terminal.SanitizeLine(actionName))
			return err
		}
		_, err := fmt.Fprintf(destination, "%s for %s. Pass --json to inspect full payloads.\n",
			summaryCount(len(events), "sample event", "sample events"), terminal.SanitizeLine(actionName))
		return err
	}
}

func renderWebhookDeliveries(deliveries []api.WebhookDelivery) output.StyledRenderer {
	return func(destination io.Writer) error {
		if len(deliveries) == 0 {
			_, err := fmt.Fprintln(destination, "No deliveries yet.")
			return err
		}
		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
		view := table.New().
			Headers("ID", "STATE", "ATTEMPTS", "NEXT ATTEMPT", "CREATED").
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
		for _, delivery := range deliveries {
			nextAttempt := "—"
			if delivery.NextAttemptAt != nil && *delivery.NextAttemptAt != "" {
				nextAttempt = terminal.SanitizeLine(*delivery.NextAttemptAt)
			}
			view.Row(
				strconv.FormatInt(delivery.ID, 10),
				terminal.SanitizeLine(delivery.State),
				strconv.Itoa(delivery.AttemptsCount),
				nextAttempt,
				terminal.SanitizeLine(delivery.CreatedAt),
			)
		}
		_, err := fmt.Fprintln(destination, view.String())
		return err
	}
}

func webhookState(webhook api.Webhook) string {
	if !webhook.Active {
		return "inactive"
	}
	if len(webhook.SubscribedActions) == 0 {
		return "paused"
	}
	return "active"
}
