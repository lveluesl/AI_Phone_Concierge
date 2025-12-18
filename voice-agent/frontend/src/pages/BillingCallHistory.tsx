import React, { useState, useEffect } from 'react';
import {
  voiceAgentRpc,
  CallDetail,
  ListBillingCallDetailsResponse,
  MonthSummary,
} from '../api/voiceAgentRpc';

interface BillingCallHistoryProps {
  isOpen: boolean;
  onClose: () => void;
}

const BillingCallHistory: React.FC<BillingCallHistoryProps> = ({
  isOpen,
  onClose,
}) => {
  const [callDetails, setCallDetails] = useState<CallDetail[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const [totalCost, setTotalCost] = useState(0);
  const [totalUsage, setTotalUsage] = useState(0);
  const [selectedMonth, setSelectedMonth] = useState<string>(''); // Empty means all months
  const [allMonths, setAllMonths] = useState<MonthSummary[]>([]);
  const [monthSummary, setMonthSummary] = useState<MonthSummary | null>(null);
  const limit = 50; // items per page

  useEffect(() => {
    if (isOpen) {
      setSelectedMonth(''); // Reset to all months when opening
      loadCallDetails();
    }
  }, [isOpen]);

  useEffect(() => {
    if (isOpen) {
      loadCallDetails();
    }
  }, [currentPage, selectedMonth]);

  const loadCallDetails = async () => {
    try {
      setIsLoading(true);
      setError(null);
      console.log('[BillingCallHistory] Loading call details, page:', currentPage, 'month:', selectedMonth);
      const response: ListBillingCallDetailsResponse =
        await voiceAgentRpc.listBillingCallDetails(currentPage, limit, selectedMonth || undefined);
      console.log('[BillingCallHistory] Response:', {
        itemsCount: response.items?.length || 0,
        total: response.total,
        totalCost: response.totalCost,
        totalUsage: response.totalUsage,
        monthSummary: response.monthSummary,
        allMonths: response.allMonths,
      });
      setCallDetails(response.items || []);
      setTotalPages(response.totalPages || 1);
      setTotal(response.total || 0);
      setTotalCost(response.totalCost || 0);
      setTotalUsage(response.totalUsage || 0);
      setAllMonths(response.allMonths || []);
      setMonthSummary(response.monthSummary || null);
    } catch (err: any) {
      console.error('Failed to load billing call details:', err);
      console.error('Error details:', {
        message: err?.message,
        error: err?.error,
        response: err?.response,
      });
      setError(
        err?.error?.message || err?.message || 'Failed to load billing call details'
      );
      setCallDetails([]);
    } finally {
      setIsLoading(false);
    }
  };

  // Format datetime string
  const formatDateTime = (dateStr: string): string => {
    try {
      const date = new Date(dateStr);
      return date.toLocaleString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
      });
    } catch {
      return dateStr;
    }
  };

  // Format duration (seconds to MM:SS)
  const formatDuration = (seconds: number): string => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
  };

  // Format month string (YYYY-MM) to readable format (e.g., "January 2024")
  const formatMonth = (monthStr: string): string => {
    const [year, month] = monthStr.split('-');
    const date = new Date(parseInt(year), parseInt(month) - 1);
    return date.toLocaleDateString('en-US', {
      month: 'long',
      year: 'numeric',
    });
  };

  // Get current month in YYYY-MM format
  const getCurrentMonth = (): string => {
    const now = new Date();
    return `${now.getFullYear()}-${(now.getMonth() + 1).toString().padStart(2, '0')}`;
  };

  // Export to CSV
  const exportToCSV = () => {
    if (callDetails.length === 0) {
      alert('No data to export');
      return;
    }

    // Fetch all data for export (not just current page)
    const fetchAllData = async () => {
      try {
        const allData: CallDetail[] = [];
        let page = 1;
        let hasMore = true;

        while (hasMore) {
          const response = await voiceAgentRpc.listBillingCallDetails(
            page,
            100, // Use larger limit for export
            selectedMonth || undefined
          );
          allData.push(...(response.items || []));
          hasMore = page < (response.totalPages || 1);
          page++;
        }

        // Create CSV content
        const headers = [
          'Time',
          'Type',
          'Phone Number',
          'Duration (MM:SS)',
          'Billed Minutes',
          'Cost (USD)',
          'Status',
        ];
        const rows = allData.map((detail) => [
          formatDateTime(detail.startedAt),
          detail.direction === 'IN' ? 'Inbound' : 'Outbound',
          detail.phoneNumber,
          formatDuration(detail.durationSec),
          detail.durationMin.toString(),
          detail.cost.toFixed(2),
          detail.status,
        ]);

        const csvContent = [
          headers.join(','),
          ...rows.map((row) => row.map((cell) => `"${cell}"`).join(',')),
        ].join('\n');

        // Download CSV
        const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
        const link = document.createElement('a');
        const url = URL.createObjectURL(blob);
        const monthSuffix = selectedMonth ? `_${selectedMonth}` : '';
        link.setAttribute(
          'href',
          url
        );
        link.setAttribute(
          'download',
          `billing_call_history${monthSuffix}_${new Date().toISOString().split('T')[0]}.csv`
        );
        link.style.visibility = 'hidden';
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
      } catch (err) {
        console.error('Failed to export CSV:', err);
        alert('Failed to export CSV');
      }
    };

    fetchAllData();
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-gray-600 bg-opacity-50 overflow-y-auto h-full w-full z-50">
      <div className="relative top-20 mx-auto p-5 border w-11/12 max-w-6xl shadow-lg rounded-md bg-white">
        {/* Modal Header */}
        <div className="flex items-center justify-between pb-3 border-b border-gray-200 mb-4">
          <h2 className="text-2xl font-bold text-[#3b3b3b]">Billing History</h2>
          <div className="flex items-center space-x-3">
            {/* Export CSV Button */}
            {callDetails.length > 0 && (
              <button
                onClick={exportToCSV}
                className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-4 rounded-lg transition-colors flex items-center space-x-2"
                title="Export to CSV"
              >
                <svg
                  className="w-5 h-5"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"
                  />
                </svg>
                <span>Export CSV</span>
              </button>
            )}
            <button
              onClick={onClose}
              className="text-gray-400 hover:text-gray-600 transition-colors"
            >
              <svg
                className="h-6 w-6"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M6 18L18 6M6 6l12 12"
                />
              </svg>
            </button>
          </div>
        </div>

        {/* Month Selector */}
        {allMonths.length > 0 && (
          <div className="mb-4">
            <label className="block text-sm font-medium text-[#3b3b3b] mb-2">
              Filter by Month
            </label>
            <select
              value={selectedMonth}
              onChange={(e) => {
                setSelectedMonth(e.target.value);
                setCurrentPage(1); // Reset to first page when changing month
              }}
              className="w-full md:w-auto px-4 py-2 border border-[#e0ddcc] rounded-lg focus:ring-2 focus:ring-[#E5A303] focus:border-transparent bg-white"
            >
              <option value="">All</option>
              {allMonths.map((month) => (
                <option key={month.month} value={month.month}>
                  {formatMonth(month.month)} ({month.callCount} calls)
                </option>
              ))}
            </select>
          </div>
        )}

        {/* Month Summary (if month is selected) */}
        {selectedMonth && monthSummary && (
          <div className="mb-4 p-4 bg-[#f8f3e0] rounded-lg border border-[#e0ddcc]">
            <h3 className="text-lg font-semibold text-[#3b3b3b] mb-3">
              {formatMonth(selectedMonth)} Summary
            </h3>
            <div className="grid grid-cols-3 gap-4 text-center">
              <div>
                <div className="text-sm text-[#a5a5a5]">Minutes Used</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">
                  {monthSummary.totalUsage} min
                </div>
              </div>
              <div>
                <div className="text-sm text-[#a5a5a5]">Total Usage</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">
                  {monthSummary.totalUsage} min
                </div>
              </div>
              <div>
                <div className="text-sm text-[#a5a5a5]">Total Cost</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">
                  ${monthSummary.totalCost.toFixed(2)}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Overall Summary (if no month selected) */}
        {!selectedMonth && (
          <div className="mb-4 p-4 bg-[#f8f3e0] rounded-lg">
            <div className="grid grid-cols-3 gap-4 text-center">
              <div>
                <div className="text-sm text-[#a5a5a5]">Total Calls</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">{total}</div>
              </div>
              <div>
                <div className="text-sm text-[#a5a5a5]">Total Usage</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">
                  {totalUsage} min
                </div>
              </div>
              <div>
                <div className="text-sm text-[#a5a5a5]">Total Cost</div>
                <div className="text-2xl font-bold text-[#3b3b3b]">
                  ${totalCost.toFixed(2)}
                </div>
              </div>
            </div>
          </div>
        )}

        {/* Details Table */}
        {isLoading ? (
          <div className="text-center py-12">
            <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-[#E5A303]"></div>
            <p className="mt-4 text-[#3b3b3b]">Loading billing history...</p>
          </div>
        ) : error ? (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-red-800">
            {error}
          </div>
        ) : callDetails.length === 0 ? (
          <div className="text-center py-12">
            <p className="text-[#3b3b3b] text-lg">No billing history found</p>
          </div>
        ) : (
          <>
            <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] overflow-hidden mb-4">
              <div className="overflow-x-auto max-h-96">
                <table className="min-w-full divide-y divide-[#e0ddcc]">
                  <thead className="bg-[#f8f3e0] sticky top-0">
                    <tr>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Time
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Type
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Phone Number
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Duration
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Billed Minutes
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Cost
                      </th>
                      <th className="px-4 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Status
                      </th>
                    </tr>
                  </thead>
                  <tbody className="bg-white divide-y divide-[#e0ddcc]">
                    {callDetails.map((detail, index) => (
                      <tr
                        key={detail.callId}
                        className={index % 2 === 0 ? 'bg-white' : 'bg-[#fafafa]'}
                      >
                        <td className="px-4 py-3 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {formatDateTime(detail.startedAt)}
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap">
                          <span
                            className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                              detail.direction === 'IN'
                                ? 'bg-blue-100 text-blue-800'
                                : 'bg-green-100 text-green-800'
                            }`}
                          >
                            {detail.direction === 'IN' ? 'Inbound' : 'Outbound'}
                          </span>
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {detail.phoneNumber}
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {formatDuration(detail.durationSec)}
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {detail.durationMin} min
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap text-sm font-medium text-[#3b3b3b]">
                          ${detail.cost.toFixed(2)}
                        </td>
                        <td className="px-4 py-3 whitespace-nowrap">
                          <span
                            className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                              detail.status === 'COMPLETED'
                                ? 'bg-green-100 text-green-800'
                                : detail.status === 'IN_PROGRESS'
                                ? 'bg-yellow-100 text-yellow-800'
                                : 'bg-gray-100 text-gray-800'
                            }`}
                          >
                            {detail.status}
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Pagination */}
            {totalPages > 1 && (
              <div className="flex items-center justify-between">
                <div className="text-sm text-[#3b3b3b]">
                  Showing page {currentPage} of {totalPages} ({total} total calls)
                </div>
                <div className="flex space-x-2">
                  <button
                    onClick={() => setCurrentPage((p) => Math.max(1, p - 1))}
                    disabled={currentPage === 1}
                    className={`px-4 py-2 rounded-lg font-semibold transition-colors ${
                      currentPage === 1
                        ? 'bg-gray-200 text-gray-400 cursor-not-allowed'
                        : 'bg-[#E5A303] hover:bg-[#d49402] text-white'
                    }`}
                  >
                    Previous
                  </button>
                  <button
                    onClick={() =>
                      setCurrentPage((p) => Math.min(totalPages, p + 1))
                    }
                    disabled={currentPage === totalPages}
                    className={`px-4 py-2 rounded-lg font-semibold transition-colors ${
                      currentPage === totalPages
                        ? 'bg-gray-200 text-gray-400 cursor-not-allowed'
                        : 'bg-[#E5A303] hover:bg-[#d49402] text-white'
                    }`}
                  >
                    Next
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
};

export default BillingCallHistory;

