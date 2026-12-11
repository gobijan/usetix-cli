package commands

import (
	"fmt"
	"io"
	"os"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/spf13/cobra"

	"github.com/gobijan/usetix-cli/internal/api"
	"github.com/gobijan/usetix-cli/internal/appctx"
	"github.com/gobijan/usetix-cli/internal/output"
	"github.com/gobijan/usetix-cli/internal/terminal"
)

func NewOrders(runtime *appctx.Runtime) *cobra.Command {
	command := &cobra.Command{
		Use:   "orders",
		Short: "Work with orders",
		Long: `View and manage Usetix orders.

Listing and pagination:
  usetix orders list                 First 50 orders
  usetix orders list --limit 25      Choose a page size from 1 to 100
  usetix orders list --page CURSOR   Continue from the cursor printed below a page
  usetix orders list --all           Fetch every page automatically

When another page exists, the list output prints the next cursor. Pass it to
--page to continue, or use --all for the complete filtered result.

Order identifiers accepted by show, tickets, refund, cancel, resend-confirmation, archive, and unarchive:
  Order code  Human-friendly code, for example 8WZN-28GT
  Public ID   Stable API identifier, for example sm1KWiRAShvptqKrYzh6AKKJ

Formatting and letter case in an order code are ignored.`,
		Example: `  usetix orders list
  usetix orders list --all
  usetix orders show 8WZN-28GT`,
	}
	command.AddCommand(
		newOrdersList(runtime),
		newOrdersShow(runtime),
		newOrdersTickets(runtime),
		newOrdersRefund(runtime),
		newOrdersCancel(runtime),
		newOrdersResendConfirmation(runtime),
		newOrdersArchive(runtime),
		newOrdersUnarchive(runtime),
	)
	return command
}

func newOrdersList(runtime *appctx.Runtime) *cobra.Command {
	query := api.OrdersQuery{Limit: 50}
	var all bool
	command := &cobra.Command{
		Use:   "list",
		Short: "List orders with cursor pagination and revenue stats",
		Long: `List orders and aggregate revenue for the selected filters.

The command returns the first 50 orders by default. Use --limit to choose a
page size from 1 to 100, --page with the opaque next-page cursor printed by the
previous request, or --all to follow every page automatically.

--query searches order codes, public IDs, customer names, email addresses,
payment IDs, ticket codes, voucher-purchase IDs, voucher codes, and event slugs
prefixed with @.`,
		Example: `  usetix orders list --period all
  usetix orders list --query 8WZN-28GT
  usetix orders list --limit 25 --page NEXT_PAGE
  usetix orders list --all --json`,
		Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			if query.Limit < 1 || query.Limit > 100 {
				return output.ErrUsage("--limit must be between 1 and 100")
			}
			client, target, err := runtime.APIClient()
			if err != nil {
				return err
			}
			var response api.OrdersResponse
			if all {
				response, err = client.ListAllOrders(command.Context(), query)
			} else {
				response, err = client.ListOrders(command.Context(), query)
			}
			if err != nil {
				return NormalizeError(err)
			}
			if runtime.OutputFormat() == output.FormatCount {
				_, err := fmt.Fprintln(runtime.Stdout, response.Pagination.TotalCount)
				return err
			}

			data := any(response)
			if runtime.OutputFormat() == output.FormatIDs {
				data = orderIDs(response.Orders)
			}
			return runtime.Output().OK(
				data,
				renderOrders(response),
				output.WithSummary(orderListSummary(response)),
				output.WithNotice(profileNotice(target)),
			)
		},
	}
	command.Flags().StringVar(&query.Period, "period", "", "filter period: today, week, month, year, or all")
	command.Flags().StringVar(&query.EventSlug, "event", "", "filter to a single event slug")
	command.Flags().StringVar(&query.Query, "query", "", "free-text search across codes, names, and emails")
	command.Flags().BoolVar(&query.IncludeArchived, "include-archived", false, "include archived orders")
	command.Flags().IntVar(&query.Limit, "limit", 50, "orders per page (1-100)")
	command.Flags().StringVar(&query.Page, "page", "", "opaque next-page cursor from the previous response")
	command.Flags().BoolVar(&all, "all", false, "fetch every remaining page")
	return command
}

func newOrdersShow(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:   "show IDENTIFIER",
		Short: "Show an order with its products and admissions",
		Long: `Show one order, including its customer, payment status, commercial
product lines, and ticket admissions.

IDENTIFIER may be the human order code (8WZN-28GT) or the stable public ID
(sm1KWiRAShvptqKrYzh6AKKJ). Both are printed by "usetix orders list".`,
		Example: `  usetix orders show 8WZN-28GT
  usetix orders show sm1KWiRAShvptqKrYzh6AKKJ --json`,
		Args: requireOrderIdentifier("show"),
		RunE: func(command *cobra.Command, args []string) error {
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.GetOrder(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderDetail(order), output.WithSummary("Order "+order.DisplayNumber))
		},
	}
}

func newOrdersTickets(runtime *appctx.Runtime) *cobra.Command {
	var outputPath string
	command := &cobra.Command{
		Use:   "tickets IDENTIFIER",
		Short: "Download the multi-page print PDF for a hard-ticket batch",
		Long: `Download every active ticket of a hard-ticket batch as one multi-page A4 print
PDF (one ticket per page). Requires an owner or manager token; non-hard-ticket
orders or cancelled batches return 404. Use --output - to write to stdout.`,
		Example: `  usetix orders tickets 8WZN-28GT --output tickets-8WZN-28GT.pdf`,
		Args:    requireOrderIdentifier("tickets"),
		RunE: func(command *cobra.Command, args []string) error {
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			var file *os.File
			open := func() (io.Writer, error) {
				if outputPath == "-" {
					return runtime.Stdout, nil
				}
				created, err := os.Create(outputPath)
				if err != nil {
					return nil, fmt.Errorf("create output file: %w", err)
				}
				file = created
				return created, nil
			}
			response, written, err := client.ExportOrderTicketsPDF(command.Context(), args[0], open)
			if file != nil {
				if closeErr := file.Close(); err == nil {
					err = closeErr
				}
			}
			if err != nil {
				return exportError(err)
			}
			if outputPath == "-" {
				return nil
			}
			result := map[string]any{"path": outputPath, "bytes": written, "content_type": response.ContentType}
			return runtime.Output().OK(result, renderSimpleAction(fmt.Sprintf("Saved %d bytes to %s", written, outputPath)),
				output.WithSummary("Download complete"), output.WithMeta("status", response.StatusCode))
		},
	}
	command.Flags().StringVarP(&outputPath, "output", "o", "", "file to write the PDF to, or - for stdout")
	_ = command.MarkFlagRequired("output")
	return command
}

func newOrdersRefund(runtime *appctx.Runtime) *cobra.Command {
	var amount string
	var yes bool
	command := &cobra.Command{
		Use:   "refund IDENTIFIER",
		Short: "Refund an order, fully or partially",
		Long: "Refund a paid order identified by order code or public ID. Pass --amount for a partial refund; omit it for a full refund.\n" +
			"Orders that qualify for whole-booking cancellation must use: usetix orders cancel",
		Example: `  usetix orders refund 8WZN-28GT --amount 5.00 --yes
  usetix orders refund sm1KWiRAShvptqKrYzh6AKKJ --yes`,
		Args: requireOrderIdentifier("refund"),
		RunE: func(command *cobra.Command, args []string) error {
			if !yes {
				return output.ErrUsageHint("refunds require explicit confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.RefundOrder(command.Context(), args[0], amount)
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderAction("Refund started", order), output.WithSummary("Refund started"))
		},
	}
	command.Flags().StringVar(&amount, "amount", "", "partial refund amount, e.g. 5.00 (omit for a full refund)")
	command.Flags().BoolVar(&yes, "yes", false, "confirm the refund")
	return command
}

func newOrdersCancel(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "cancel IDENTIFIER",
		Short:   "Cancel a booking and refund the full remaining amount",
		Long:    "Cancel a whole booking identified by order code or public ID and refund its full remaining amount.",
		Example: `  usetix orders cancel 8WZN-28GT --yes`,
		Args:    requireOrderIdentifier("cancel"),
		RunE: func(command *cobra.Command, args []string) error {
			if !yes {
				return output.ErrUsageHint("booking cancellation requires explicit confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.CancelOrder(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderAction("Booking cancelled", order), output.WithSummary("Booking cancelled"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm the cancellation")
	return command
}

func newOrdersArchive(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:     "archive IDENTIFIER",
		Short:   "Archive an order and release its inventory",
		Long:    "Archive an order identified by order code or public ID and release its inventory.",
		Example: `  usetix orders archive 8WZN-28GT --yes`,
		Args:    requireOrderIdentifier("archive"),
		RunE: func(command *cobra.Command, args []string) error {
			if !yes {
				return output.ErrUsageHint("archiving releases the order's inventory and requires confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.ArchiveOrder(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderAction("Archived", order), output.WithSummary("Order archived"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm archiving")
	return command
}

func newOrdersUnarchive(runtime *appctx.Runtime) *cobra.Command {
	return &cobra.Command{
		Use:     "unarchive IDENTIFIER",
		Short:   "Restore an archived order",
		Long:    "Restore an archived order identified by order code or public ID.",
		Example: `  usetix orders unarchive 8WZN-28GT`,
		Args:    requireOrderIdentifier("unarchive"),
		RunE: func(command *cobra.Command, args []string) error {
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.UnarchiveOrder(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderAction("Unarchived", order), output.WithSummary("Order unarchived"))
		},
	}
}

func newOrdersResendConfirmation(runtime *appctx.Runtime) *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:   "resend-confirmation IDENTIFIER",
		Short: "Resend the confirmation email to the buyer or guest-list delivery address",
		Long: `Queue a confirmation email resend to the order's customer_email or guest-list
delivery_email. Use the order's shop_url to share it with another address.`,
		Example: "  usetix orders resend-confirmation 8WZN-28GT --yes",
		Args:    requireOrderIdentifier("resend-confirmation"),
		RunE: func(command *cobra.Command, args []string) error {
			if !yes {
				return output.ErrUsageHint("resending a confirmation email notifies the buyer and requires confirmation", "Re-run with --yes")
			}
			client, _, err := runtime.APIClient()
			if err != nil {
				return err
			}
			order, err := client.ResendOrderConfirmation(command.Context(), args[0])
			if err != nil {
				return NormalizeError(err)
			}
			return runtime.Output().OK(order, renderOrderAction("Confirmation resend queued", order),
				output.WithSummary("Confirmation resend queued"))
		},
	}
	command.Flags().BoolVar(&yes, "yes", false, "confirm resending the confirmation email")
	return command
}

func requireOrderIdentifier(action string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) == 1 {
			return nil
		}
		return output.ErrUsageHint(
			fmt.Sprintf("orders %s requires exactly one order identifier", action),
			"Use an order code or public ID. Run: usetix orders "+action+" --help",
		)
	}
}

func orderListSummary(response api.OrdersResponse) string {
	if len(response.Orders) == response.Pagination.TotalCount {
		return summaryCount(len(response.Orders), "order", "orders")
	}
	return fmt.Sprintf("%d of %d orders", len(response.Orders), response.Pagination.TotalCount)
}

// orderIDs projects the stable public IDs expected by --ids-only.
func orderIDs(orders []api.Order) []map[string]any {
	projection := make([]map[string]any, 0, len(orders))
	for _, order := range orders {
		projection = append(projection, map[string]any{"id": order.PublicID})
	}
	return projection
}

// ordersTable lists orders as rows; the orders list and a customer's orders share it.
func ordersTable(orders []api.Order) *table.Table {
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
	view := table.New().
		Headers("ORDER", "STATUS", "CUSTOMER", "TOTAL", "ITEMS", "PUBLIC ID").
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
	for _, order := range orders {
		view.Row(
			terminal.SanitizeLine(order.DisplayNumber),
			order.Status,
			terminal.SanitizeLine(order.CustomerName),
			order.Total.Amount+" "+order.Total.Currency,
			fmt.Sprintf("%d", orderProductCount(order)),
			terminal.SanitizeLine(order.PublicID),
		)
	}
	return view
}

func renderOrders(response api.OrdersResponse) output.StyledRenderer {
	return func(destination io.Writer) error {
		if _, err := fmt.Fprintln(destination, ordersTable(response.Orders).String()); err != nil {
			return err
		}
		_, err := fmt.Fprintf(destination, "\n%d orders · %s %s revenue\n",
			response.Stats.OrderCount,
			response.Stats.Revenue.Amount,
			response.Stats.Revenue.Currency,
		)
		if err != nil {
			return err
		}
		if response.Pagination.NextPage != nil {
			_, err = fmt.Fprintf(destination,
				"Showing %d of %d. Continue with --page %s or use --all.\n",
				len(response.Orders),
				response.Pagination.TotalCount,
				terminal.SanitizeLine(*response.Pagination.NextPage),
			)
		}
		return err
	}
}

func renderOrderDetail(order api.OrderDetail) output.StyledRenderer {
	return func(destination io.Writer) error {
		title := lipgloss.NewStyle().Bold(true).Render("Order " + terminal.SanitizeLine(order.DisplayNumber))
		if _, err := fmt.Fprintf(destination, "%s (%s)\n", title, terminal.SanitizeLine(order.PublicID)); err != nil {
			return err
		}
		lines := []string{
			"  Status    " + order.Status,
			"  Origin    " + order.Origin,
			"  Customer  " + terminal.SanitizeLine(order.CustomerName),
			"  Total     " + order.Total.Amount + " " + order.Total.Currency,
			"  Provider  " + order.PaymentProvider,
		}
		if order.OutsidePayment != nil {
			lines = append(lines, "  Paid      "+outsidePayment(*order.OutsidePayment))
		}
		if order.SalesPoint != nil {
			lines = append(lines, "  Sold at   "+terminal.SanitizeLine(order.SalesPoint.Name)+" (sales point)")
		}
		if order.ShopURL != "" {
			lines = append(lines, "  Order link  "+terminal.SanitizeLine(order.ShopURL))
		}
		if order.CustomerEmail != nil {
			lines = append(lines, "  Email     "+terminal.SanitizeLine(*order.CustomerEmail))
		}
		if order.Archived {
			lines = append(lines, "  Archived  yes")
		}
		for _, line := range lines {
			if _, err := fmt.Fprintln(destination, line); err != nil {
				return err
			}
		}
		if len(order.Lines) == 0 && len(order.Items) == 0 {
			return nil
		}
		if _, err := fmt.Fprintln(destination); err != nil {
			return err
		}
		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
		if len(order.Lines) > 0 {
			products := table.New().
				Headers("PRODUCT", "TYPE", "QUANTITY", "TOTAL", "CREDIT", "RECIPIENT").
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
			for _, line := range order.Lines {
				recipient := "—"
				credit := "—"
				if line.VoucherPurchase != nil {
					recipient = terminal.SanitizeLine(optionalString(line.VoucherPurchase.RecipientName))
					credit = line.VoucherPurchase.VoucherAmount.Amount + " " + line.VoucherPurchase.VoucherAmount.Currency
					if line.VoucherPurchase.BonusAmount.Amount != "" && line.VoucherPurchase.BonusAmount.Amount != "0.0" && line.VoucherPurchase.BonusAmount.Amount != "0.00" {
						credit += " (+" + line.VoucherPurchase.BonusAmount.Amount + " bonus)"
					}
				}
				products.Row(
					terminal.SanitizeLine(line.Name),
					terminal.SanitizeLine(line.ProductType),
					fmt.Sprintf("%d", line.Quantity),
					line.Total.Amount+" "+line.Total.Currency,
					credit,
					recipient,
				)
			}
			if _, err := fmt.Fprintln(destination, products.String()); err != nil {
				return err
			}
		}
		if len(order.Items) == 0 {
			return nil
		}
		if len(order.Lines) > 0 {
			if _, err := fmt.Fprintln(destination); err != nil {
				return err
			}
		}
		view := table.New().
			Headers("TICKET", "ATTENDEE", "CODE", "EVENT", "REDEEMED").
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
		for _, item := range order.Items {
			attendee := "—"
			if item.AttendeeName != nil {
				attendee = terminal.SanitizeLine(*item.AttendeeName)
			}
			redeemed := "no"
			if item.Redeemed {
				redeemed = "yes"
			}
			view.Row(
				terminal.SanitizeLine(item.TicketTitle),
				attendee,
				terminal.SanitizeLine(item.DisplayCheckInCode),
				terminal.SanitizeLine(item.EventSlug),
				redeemed,
			)
		}
		_, err := fmt.Fprintln(destination, view.String())
		return err
	}
}

// outsidePayment says where a box_office order was paid; Usetix records only
// that, never the money itself.
func outsidePayment(payment api.OrderOutsidePayment) string {
	method := map[string]string{
		"till":          "at your till",
		"bank_transfer": "by bank transfer",
		"invoice":       "on invoice",
		"sales_point":   "at the sales point",
		"other":         "otherwise",
	}[payment.Method]
	if method == "" {
		method = terminal.SanitizeLine(payment.Method)
	}
	paid := "outside Usetix, " + method
	if payment.Reference != nil && *payment.Reference != "" {
		paid += " · " + terminal.SanitizeLine(*payment.Reference)
	}
	return paid
}

func orderProductCount(order api.Order) int {
	if order.ProductQuantity > 0 {
		return order.ProductQuantity
	}
	if order.LineCount > 0 {
		return order.LineCount
	}
	return order.ItemCount
}

func renderOrderAction(action string, order api.Order) output.StyledRenderer {
	return func(destination io.Writer) error {
		mark := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Green).Render("✓")
		_, err := fmt.Fprintf(destination, "%s %s · order %s · status %s\n",
			mark, action, terminal.SanitizeLine(order.DisplayNumber), order.Status)
		return err
	}
}
