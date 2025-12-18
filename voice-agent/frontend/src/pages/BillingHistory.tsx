import React, { useState, useEffect } from 'react';
import { useNavigate, useLocation } from 'react-router-dom';
import {
  voiceAgentRpc,
  BillingEntry,
  ListBillingHistoryResponse,
} from '../api/voiceAgentRpc';

const BillingHistory: React.FC = () => {
  const navigate = useNavigate();
  const location = useLocation();
  const [billingData, setBillingData] = useState<BillingEntry[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [currentPage, setCurrentPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [total, setTotal] = useState(0);
  const limit = 12; // items per page

  useEffect(() => {
    loadBillingHistory();
  }, [currentPage]);

  const loadBillingHistory = async () => {
    try {
      setIsLoading(true);
      setError(null);
      const response: ListBillingHistoryResponse =
        await voiceAgentRpc.listBillingHistory(currentPage, limit);
      setBillingData(response.items || []);
      setTotalPages(response.totalPages || 1);
      setTotal(response.total || 0);
    } catch (err: any) {
      console.error('Failed to load billing history:', err);
      setError(
        err?.error?.message || err?.message || 'Failed to load billing history'
      );
      setBillingData([]);
    } finally {
      setIsLoading(false);
    }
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

  // Export to CSV
  const exportToCSV = () => {
    if (billingData.length === 0) {
      alert('No data to export');
      return;
    }

    // Fetch all data for export (not just current page)
    const fetchAllData = async () => {
      try {
        const allData: BillingEntry[] = [];
        let page = 1;
        let hasMore = true;

        while (hasMore) {
          const response = await voiceAgentRpc.listBillingHistory(page, 100);
          allData.push(...(response.items || []));
          hasMore = page < (response.totalPages || 1);
          page++;
        }

        // Create CSV content
        const headers = ['Month', 'Usage (Minutes)', 'Cost (USD)', 'Plan Type', 'Call Count'];
        const rows = allData.map((entry) => [
          formatMonth(entry.month),
          entry.usage.toString(),
          entry.cost.toFixed(2),
          entry.planType,
          entry.callCount.toString(),
        ]);

        const csvContent = [
          headers.join(','),
          ...rows.map((row) => row.map((cell) => `"${cell}"`).join(',')),
        ].join('\n');

        // Download CSV
        const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
        const link = document.createElement('a');
        const url = URL.createObjectURL(blob);
        link.setAttribute('href', url);
        link.setAttribute('download', `billing_history_${new Date().toISOString().split('T')[0]}.csv`);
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

  return (
    <div className="min-h-screen bg-[#f8f3e0]">
      {/* Header */}
      <div className="bg-white border-b border-[#e0ddcc]">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex items-center justify-between">
            <div className="flex items-center space-x-4">
              <button
                onClick={() => {
                  // Get return path from navigation state, or use browser history with fallback
                  const returnTo = location.state?.from;
                  if (returnTo) {
                    navigate(returnTo);
                  } else if (window.history.length > 1) {
                    navigate(-1);
                  } else {
                    navigate('/voice-agent-main');
                  }
                }}
                className="text-[#3b3b3b] hover:text-[#E5A303] transition-colors"
              >
                <svg
                  className="w-6 h-6"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M15 19l-7-7 7-7"
                  />
                </svg>
              </button>
              <h1 className="text-2xl font-bold text-[#3b3b3b]">
                Billing History
              </h1>
            </div>
            <button
              onClick={exportToCSV}
              className="bg-[#E5A303] hover:bg-[#d49402] text-white font-semibold py-2 px-4 rounded-lg transition-colors flex items-center space-x-2"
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
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {isLoading ? (
          <div className="text-center py-12">
            <div className="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-[#E5A303]"></div>
            <p className="mt-4 text-[#3b3b3b]">Loading billing history...</p>
          </div>
        ) : error ? (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-red-800">
            {error}
          </div>
        ) : billingData.length === 0 ? (
          <div className="text-center py-12">
            <p className="text-[#3b3b3b] text-lg">No billing history found</p>
          </div>
        ) : (
          <>
            {/* Billing Table */}
            <div className="bg-white rounded-lg shadow-sm border border-[#e0ddcc] overflow-hidden">
              <div className="overflow-x-auto">
                <table className="min-w-full divide-y divide-[#e0ddcc]">
                  <thead className="bg-[#f8f3e0]">
                    <tr>
                      <th className="px-6 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Month
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Usage (Minutes)
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Cost (USD)
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Plan Type
                      </th>
                      <th className="px-6 py-3 text-left text-xs font-medium text-[#3b3b3b] uppercase tracking-wider">
                        Call Count
                      </th>
                    </tr>
                  </thead>
                  <tbody className="bg-white divide-y divide-[#e0ddcc]">
                    {billingData.map((entry, index) => (
                      <tr
                        key={entry.month}
                        className={index % 2 === 0 ? 'bg-white' : 'bg-[#fafafa]'}
                      >
                        <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-[#3b3b3b]">
                          {formatMonth(entry.month)}
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {entry.usage.toLocaleString()}
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap text-sm text-[#3b3b3b]">
                          ${entry.cost.toFixed(2)}
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap">
                          <span
                            className={`inline-flex px-2 py-1 text-xs font-semibold rounded-full ${
                              entry.planType === 'PRO'
                                ? 'bg-green-100 text-green-800'
                                : 'bg-gray-100 text-gray-800'
                            }`}
                          >
                            {entry.planType}
                          </span>
                        </td>
                        <td className="px-6 py-4 whitespace-nowrap text-sm text-[#3b3b3b]">
                          {entry.callCount}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            {/* Pagination */}
            {totalPages > 1 && (
              <div className="mt-6 flex items-center justify-between">
                <div className="text-sm text-[#3b3b3b]">
                  Showing page {currentPage} of {totalPages} ({total} total
                  months)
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

export default BillingHistory;

