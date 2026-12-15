import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

import { createMockPayment, monthsOf } from '@/__tests__/fixtures';
import { PaymentTable } from '@/components/payments/payment-table';
import { formatCurrency } from '@/lib/shared/utils';

const withExactText =
  (value: string) => (_: string, element: Element | null) => {
    if (!element) {
      return false;
    }

    return (
      element.textContent === value &&
      Array.from(element.children).every((child) => child.textContent !== value)
    );
  };

describe('PaymentTable', () => {
  describe('running balance computation', () => {
    it('starts running balance from openingBalance and updates each month', () => {
      const payment = createMockPayment({
        openingBalance: '100',
        monthPayments: monthsOf({ 0: '50' }),
        monthCharges: monthsOf({ 0: '200' }),
        // running balance after Jan: 100 + 50 - 200 = -50
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      expect(
        screen.getAllByText(withExactText(formatCurrency(100))).length
      ).toBeGreaterThanOrEqual(1);
      expect(
        screen.getAllByText(withExactText(formatCurrency(-50))).length
      ).toBeGreaterThanOrEqual(1);
    });

    it('accumulates balance across multiple months', () => {
      const payment = createMockPayment({
        openingBalance: '0',
        monthPayments: monthsOf({ 0: '100', 1: '0', 2: '300' }),
        monthCharges: monthsOf({ 0: '0', 1: '200', 2: '0' }),
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      expect(
        screen.getAllByText(withExactText(formatCurrency(-100))).length
      ).toBeGreaterThanOrEqual(1);
      expect(
        screen.getAllByText(withExactText(formatCurrency(200))).length
      ).toBeGreaterThanOrEqual(1);
    });

    it('applies text-red-600 class for negative running balance', () => {
      const payment = createMockPayment({
        openingBalance: '0',
        monthPayments: monthsOf({ 0: '0' }),
        monthCharges: monthsOf({ 0: '100' }),
      });

      const { container } = render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      const redCells = container.querySelectorAll('.text-red-600');
      const hasNegative = Array.from(redCells).some((el) =>
        el.textContent?.includes(formatCurrency(-100))
      );
      expect(hasNegative).toBe(true);
    });

    it('applies text-green-600 class for positive running balance', () => {
      const payment = createMockPayment({
        openingBalance: '0',
        monthPayments: monthsOf({ 0: '100' }),
        monthCharges: monthsOf({ 0: '0' }),
      });

      const { container } = render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      const greenCells = container.querySelectorAll('.text-green-600');
      const hasPositive = Array.from(greenCells).some((el) =>
        el.textContent?.includes(formatCurrency(100))
      );
      expect(hasPositive).toBe(true);
    });
  });

  describe('month link generation', () => {
    it('renders links with correct href pattern when disableLinks is false', () => {
      const payment = createMockPayment({
        year: 2024,
        monthPayments: monthsOf({ 0: '1' }),
      });

      render(<PaymentTable payment={payment} apartmentId="apt-42" />);

      const links = screen.getAllByRole('link');
      // January link: /dashboard/charges/apt-42?month=2024-01
      const janLinks = links.filter((l) =>
        l.getAttribute('href')?.includes('2024-01')
      );
      expect(janLinks.length).toBeGreaterThan(0);
      expect(janLinks[0]).toHaveAttribute(
        'href',
        '/dashboard/charges/apt-42?month=2024-01'
      );
    });

    it('renders December link with month=2024-12', () => {
      const payment = createMockPayment({
        year: 2024,
        monthPayments: monthsOf({ 11: '1' }),
      });

      render(<PaymentTable payment={payment} apartmentId="apt-42" />);

      const decLinks = screen
        .getAllByRole('link')
        .filter((l) => l.getAttribute('href')?.includes('2024-12'));
      expect(decLinks.length).toBeGreaterThan(0);
    });

    it('does not render links when disableLinks is true', () => {
      const payment = createMockPayment({
        year: 2024,
        monthPayments: monthsOf({ 0: '1' }),
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-42" disableLinks />
      );

      expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });
  });

  describe('totals row', () => {
    it('renders correct total payments in the footer', () => {
      const payment = createMockPayment({
        monthPayments: monthsOf({ 0: '100', 2: '200', 11: '50' }),
        // Total: 350
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      expect(
        screen.getAllByText(withExactText(formatCurrency(350))).length
      ).toBeGreaterThanOrEqual(1);
    });

    it('renders correct total charges in the footer', () => {
      const payment = createMockPayment({
        monthCharges: monthsOf({ 1: '300', 10: '100' }),
        // Total charges: 400
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      expect(
        screen.getAllByText(withExactText(formatCurrency(400))).length
      ).toBeGreaterThanOrEqual(1);
    });

    it('includes the opening surplus and debt in the footer totals', () => {
      const payment = createMockPayment({
        openingSurplus: '80.65',
        openingDebt: '20',
        openingBalance: '60.65',
        monthPayments: monthsOf({ 0: '800' }),
        monthCharges: monthsOf({ 0: '889.2' }),
        closingBalance: '-28.55',
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      const footerCells = screen.getByText('Razem').parentElement?.children;
      expect(footerCells?.[1].textContent).toBe(formatCurrency(880.65));
      expect(footerCells?.[2].textContent).toBe(formatCurrency(909.2));
      expect(footerCells?.[3].textContent).toBe(formatCurrency(-28.55));
    });

    it('shows the opening values as totals when every month is zero', () => {
      const payment = createMockPayment({
        openingSurplus: '15',
        openingDebt: '40',
        openingBalance: '-25',
        closingBalance: '-25',
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      const footerCells = screen.getByText('Razem').parentElement?.children;
      expect(footerCells?.[1].textContent).toBe(formatCurrency(15));
      expect(footerCells?.[2].textContent).toBe(formatCurrency(40));
    });

    it('hides months where both payments and charges are zero', () => {
      const payment = createMockPayment({
        monthPayments: monthsOf({ 1: '100' }),
      });

      render(
        <PaymentTable payment={payment} apartmentId="apt-1" disableLinks />
      );

      expect(screen.queryByText('Styczeń')).not.toBeInTheDocument();
      expect(screen.getByText('Luty')).toBeInTheDocument();
    });
  });

  it('colours opening and closing balances by their sign', () => {
    const { rerender } = render(
      <PaymentTable
        payment={createMockPayment({
          openingBalance: '-5',
          closingBalance: '7',
        })}
        apartmentId="apt-1"
        disableLinks
      />
    );

    expect(
      screen.getByText('Bilans otwarcia').parentElement?.lastChild
    ).toHaveClass('text-red-600');
    expect(screen.getByText(withExactText(formatCurrency(7)))).toHaveClass(
      'text-green-600'
    );

    rerender(
      <PaymentTable
        payment={createMockPayment({
          openingBalance: '3',
          closingBalance: '-2',
          monthPayments: monthsOf({ 0: '3' }),
          monthCharges: monthsOf({ 0: '3' }),
        })}
        apartmentId="apt-1"
        disableLinks
      />
    );

    expect(
      screen.getByText('Bilans otwarcia').parentElement?.lastChild
    ).toHaveClass('text-green-600');
    expect(screen.getByText(withExactText(formatCurrency(-2)))).toHaveClass(
      'text-red-600'
    );
  });

  it('hides months after the charge cutoff', () => {
    render(
      <PaymentTable
        payment={createMockPayment({
          monthPayments: monthsOf({ 0: '10' }),
          monthCharges: monthsOf({ 0: '10', 1: '20' }),
        })}
        apartmentId="apt-1"
        disableLinks
        cutoffPeriod="202401"
      />
    );

    expect(screen.getByText('Styczeń')).toBeInTheDocument();
    expect(screen.queryByText('Luty')).not.toBeInTheDocument();
  });
});
