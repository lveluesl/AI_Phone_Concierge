import axiosInstance from './axiosInstance';

// RPC response interface
interface RPCResponse<T> {
  result: T;
  error?: {
    code: number;
    message: string;
  };
}

// Check PRO subscription status response
export interface CheckProStatusResponse {
  hasProSubscription: boolean;
  message: string;
}

// Create agent request
export interface CreateAgentRequest {
  name: string;
  greeting: string;
}

// Create agent response
export interface CreateAgentResponse {
  agent: {
    id: string;
    userId: string;
    name: string;
    createdAt: string;
  };
}

// Update agent request
export interface UpdateAgentRequest {
  agentId: string;
  greeting?: string;
  settings?: {
    maxSingleCallDuration?: number;
  };
  elevenLabs?: {
    voiceId?: string;
  };
}

// Update agent response
export interface UpdateAgentResponse {
  agent: Agent;
}

// Provision phone number response
export interface ProvisionPhoneNumberResponse {
  phoneNumber: {
    id: string;
    e164: string;
    status: string;
    routing: {
      mode: string;
      forwardTo?: string;
    };
    createdAt: string;
  };
}

// Agent interface
export interface Agent {
  id: string;
  userId: string;
  name: string;
  greeting: string;
  status: string;
  createdAt: string;
  updatedAt: string;
  phoneNumber?: string; // E164 format phone number
  settings?: {
    maxSingleCallDuration?: number;
    enableRecording?: boolean;
    escalationEnabled?: boolean;
    escalationNumber?: string;
  };
  elevenLabs?: {
    voiceId?: string;
    modelId?: string;
    outputFormat?: string;
  };
}

// User interface
export interface User {
  id: string;
  email: string;
  userType: string;
  fullName?: string;
  username: string;
  avatarUrl?: string;
  isVerified?: boolean;
  subscriptionStatus?: string;
  subscriptionPlatform?: string;
  createdAt: string;
  updatedAt?: string;
}

// User credentials interface
export interface UserCredentials {
  id: string;
  type: string;
  createdAt: string;
}

// Get current user response
export interface GetCurrentUserResponse {
  credentials: UserCredentials;
  users: User[];
}

// Call record interface - matches backend Call model
export interface CallRecord {
  id: string;
  twilioCallSid: string;
  agentId: string;
  userId: string;
  direction: string; // "IN" or "OUT"
  from: string;
  to: string;
  status: string; // SCHEDULED|RINGING|IN_PROGRESS|COMPLETED|FAILED
  startedAt?: string;
  endedAt?: string;
  durationSec?: number;
  scheduledAt?: string; // ISO 8601 datetime string for scheduled calls
  maxDuration?: number; // Max duration in seconds for scheduled calls
  createdAt: string;
  updatedAt: string;
  // Optional fields
  summaryId?: string;
  summaryText?: string; // Loaded from CallSummary
  hasTranscript?: boolean;
  transcriptId?: string;
}

// List calls response
export interface ListCallsResponse {
  items: CallRecord[];
  nextCursor?: string;
}

// FAQ - matches backend FAQ model
export interface FAQ {
  id: string;
  agentId: string;
  question: string;
  variants?: string[]; // Question variants for better matching
  answer: string;
  updatedAt: string; // Backend only has updatedAt, not createdAt
  embeddingVectorId?: string; // Optional semantic index reference
}

// List FAQs response - matches backend response format
export interface ListFAQsResponse {
  items: FAQ[]; // Backend returns { items: [] }
}

// Get FAQ response
export interface GetFAQResponse {
  faq: FAQ;
}

// Create/update FAQ request
export interface UpsertFAQRequest {
  question: string;
  variants?: string[]; // Optional question variants
  answer: string;
}

// Create/update FAQ response - matches backend response format
export interface UpsertFAQResponse {
  faqId: string; // Backend returns faqId, not full FAQ object
  updatedAt: string;
}

// Get agent response
export interface GetAgentResponse {
  agent: Agent;
}

// Get call response
export interface GetCallResponse {
  call: CallRecord;
}

// List transcript items response
export interface TranscriptItem {
  id: string;
  transcriptId: string;
  tsMs: number;
  speaker: string; // "CALLER" | "AGENT" | "SYSTEM"
  text: string;
  final: boolean;
  turnType: string; // "TRANSCRIPT" | "FAQ" | "NOTE"
}

export interface ListTranscriptItemsResponse {
  items: TranscriptItem[];
}

// Call summary interfaces
export interface CallSummary {
  id: string;
  callId: string;
  agentId: string;
  text: string;
  confidence?: number;
  summary?: {
    names?: string[];
    dates?: string[];
    amounts?: Array<{
      value: number;
      currency: string;
    }>;
  };
  createdAt: string;
}

export interface GetCallSummaryResponse {
  summary?: CallSummary;
}

export interface SummarizeCallResponse {
  summaryId: string;
}

// List agents response
export interface ListAgentsResponse {
  agents: Agent[];
  total: number;
  page: number;
  limit: number;
}

// RPC client class
class VoiceAgentRPC {
  private async call<T>(method: string, params: any = {}): Promise<T> {
    // Connect directly to real backend - no mock data
    // if (
    //   process.env.NODE_ENV === 'development' &&
    //   !localStorage.getItem('authToken')
    // ) {
    //   return this.getMockData<T>(method, params);
    // }

    try {
      const response = await axiosInstance.post<RPCResponse<T>>('/rpc', {
        method,
        params,
      });

      if (response.data.error) {
        const rpcError = new Error(response.data.error.message);
        (rpcError as any).error = response.data.error;
        throw rpcError;
      }

      if (response.data.result === undefined) {
        throw new Error('RPC response missing result');
      }

      return response.data.result;
    } catch (error: any) {
      console.error(`RPC call failed for method ${method}:`, error);
      // If it's an axios error with response, extract the error message
      if (error.response?.data?.error) {
        const rpcError = new Error(error.response.data.error.message);
        (rpcError as any).error = error.response.data.error;
        throw rpcError;
      }
      throw error;
    }
  }

  private getMockData<T>(method: string, params: any): T {
    switch (method) {
      case 'voice_agent.check_pro_requirement':
        return {
          hasProSubscription: false,
          message: 'You need to upgrade to PRO to access Voice Agent features',
        } as T;

      case 'voice_agent.create_agent':
        return {
          agent: {
            id: 'mock-agent-' + Date.now(),
            userId: 'mock-user-id',
            name: params.name || 'Mock Agent',
            createdAt: new Date().toISOString(),
          },
        } as T;

      case 'voice_agent.provision_phone_number':
        return {
          phoneNumber: '+1 (555) 123-4567',
          twilioSid: 'mock-twilio-sid',
          status: 'assigned',
        } as T;

      case 'voice_agent.list_calls':
        return {
          items: [
            {
              id: 'call-1',
              twilioCallSid: 'CA123456',
              agentId: params.agentId || 'mock-agent',
              userId: 'mock-user',
              direction: 'IN',
              from: '+1 (555) 987-6543',
              to: '+19785612787',
              status: 'COMPLETED',
              durationSec: 180,
              startedAt: new Date(Date.now() - 3600000).toISOString(),
              endedAt: new Date(Date.now() - 3420000).toISOString(),
              createdAt: new Date(Date.now() - 3600000).toISOString(),
              updatedAt: new Date(Date.now() - 3420000).toISOString(),
            },
          ],
          nextCursor: undefined,
        } as T;

      case 'getCurrentUser':
        return {
          credentials: {
            id: 'mock-credential-id',
            type: 'email',
            createdAt: new Date().toISOString(),
          },
          users: [
            {
              id: 'mock-user-id',
              email: 'test@example.com',
              userType: 'PERSONAL',
              fullName: 'Test User',
              username: 'testuser',
              isVerified: true,
              subscriptionStatus: 'FREE',
              subscriptionPlatform: undefined,
              createdAt: new Date().toISOString(),
            },
          ],
        } as T;

      default:
        return {} as T;
    }
  }

  // Check PRO subscription status
  async checkProStatus(): Promise<CheckProStatusResponse> {
    return this.call<CheckProStatusResponse>(
      'Agent.check_pro_requirement'
    );
  }

  // Create agent
  async createAgent(request: CreateAgentRequest): Promise<CreateAgentResponse> {
    return this.call<CreateAgentResponse>('Agent.create_agent', request);
  }

  // Update agent
  async updateAgent(request: UpdateAgentRequest): Promise<UpdateAgentResponse> {
    return this.call<UpdateAgentResponse>('Agent.update_agent', request);
  }

  // Provision phone number
  async provisionPhoneNumber(
    agentId: string
  ): Promise<ProvisionPhoneNumberResponse> {
    return this.call<ProvisionPhoneNumberResponse>(
      'Agent.provision_number',
      { agentId }
    );
  }

  // List call records
  async listCalls(
    agentId: string,
    page: number = 1,
    limit: number = 20
  ): Promise<ListCallsResponse> {
    return this.call<ListCallsResponse>('Agent.list_calls', {
      agentId,
      page,
      limit,
    });
  }

  // Get agent information
  async getAgent(agentId: string): Promise<GetAgentResponse> {
    return this.call<GetAgentResponse>('Agent.get_agent', { agentId });
  }

  // List FAQs for an agent
  // Backend returns { items: FAQ[] }
  async listFAQs(agentId: string): Promise<ListFAQsResponse> {
    return this.call<ListFAQsResponse>('Agent.list_faqs', {
      agentId,
    });
  }

  // Get FAQ
  async getFAQ(faqId: string): Promise<GetFAQResponse> {
    return this.call<GetFAQResponse>('Agent.get_faq', { faqId });
  }

  // Create or update FAQ
  // Backend returns { faqId: string, updatedAt: string }
  // If faqId is null, creates new FAQ. If provided, updates existing FAQ.
  async upsertFAQ(
    agentId: string,
    faqId: string | null,
    request: UpsertFAQRequest
  ): Promise<UpsertFAQResponse> {
    return this.call<UpsertFAQResponse>('Agent.upsert_faq', {
      agentId,
      id: faqId || undefined, // Backend expects 'id' field, not 'faqId'
      question: request.question,
      variants: request.variants || [],
      answer: request.answer,
    });
  }

  // Get call details
  async getCall(callId: string): Promise<GetCallResponse> {
    return this.call<GetCallResponse>('Agent.get_call', { callId });
  }

  // List transcript items
  async listTranscriptItems(
    callId: string,
    limit: number = 100
  ): Promise<ListTranscriptItemsResponse> {
    return this.call<ListTranscriptItemsResponse>(
      'Agent.list_transcript_items',
      { callId, limit }
    );
  }

  // Summarize call
  async summarizeCall(callId: string): Promise<SummarizeCallResponse> {
    return this.call<SummarizeCallResponse>('Agent.summarize_call', { callId });
  }

  // Delete call summary
  async deleteCallSummary(callId: string): Promise<{ success: boolean }> {
    return this.call<{ success: boolean }>('Agent.delete_call_summary', {
      callId,
    });
  }

  // Get call summary
  async getCallSummary(callId: string): Promise<CallSummary | null> {
    try {
      const response = await this.call<GetCallSummaryResponse>('Agent.get_call_summary', { callId });
      return response.summary || null;
    } catch (error: any) {
      // Return null if summary doesn't exist
      if (error?.message?.includes('not found')) {
        return null;
      }
      throw error;
    }
  }

  // Start inbound call
  async startInboundCall(
    agentId: string,
    callerNumber: string
  ): Promise<{ callId: string }> {
    return this.call<{ callId: string }>('Agent.start_inbound_call', {
      agentId,
      callerNumber,
    });
  }

  // Get current user information
  async getCurrentUser(): Promise<GetCurrentUserResponse> {
    return this.call<GetCurrentUserResponse>('getCurrentUser');
  }

  // List user's agents
  async listAgents(): Promise<ListAgentsResponse> {
    return this.call<ListAgentsResponse>('Agent.list_agents', {});
  }

  // Create voice agent subscription
  async createVoiceAgentSubscription(planType: 'monthly' | 'annual' = 'monthly'): Promise<{
    checkoutUrl: string;
    sessionId: string;
  }> {
    return this.call('Agent.create_subscription', { planType });
  }

  // Create PRO subscription
  async createProSubscription(planType: 'monthly' | 'annual' = 'monthly'): Promise<{
    checkoutUrl: string;
    sessionId: string;
  }> {
    return this.call('Agent.create_pro_subscription', { planType });
  }


  // List billing history
  async listBillingHistory(
    page: number = 1,
    limit: number = 12
  ): Promise<ListBillingHistoryResponse> {
    return this.call<ListBillingHistoryResponse>(
      'Agent.list_billing_history',
      {
        page,
        limit,
      }
    );
  }

  // List billing call details (individual call records with pricing)
  async listBillingCallDetails(
    page: number = 1,
    limit: number = 50,
    month?: string // Optional: filter by month in "YYYY-MM" format
  ): Promise<ListBillingCallDetailsResponse> {
    return this.call<ListBillingCallDetailsResponse>(
      'Agent.list_billing_call_details',
      {
        page,
        limit,
        month: month || '',
      }
    );
  }

  // Delete agent
  async deleteAgent(agentId: string): Promise<{ success: boolean }> {
    return this.call<{ success: boolean }>('Agent.delete_agent', { agentId });
  }

  // Start outbound call - uses HTTP endpoint directly
  async startOutboundCall(params: {
    agentId: string;
    to: string;
    instructions?: string;
  }): Promise<{ callId: string; status: string }> {
    try {
      const response = await axiosInstance.post('/call/outbound/start', {
        agentId: params.agentId,
        to: params.to,
        instructions: params.instructions || '',
        maxAttempts: 3
      });

      if (response.data.ok && response.data.callId) {
        return {
          callId: response.data.callId,
          status: 'PENDING'
        };
      } else {
        throw new Error('Failed to start outbound call');
      }
    } catch (error: any) {
      console.error('Failed to start outbound call:', error);
      throw error;
    }
  }
}

// Billing History interfaces
export interface BillingEntry {
  month: string; // "YYYY-MM"
  usage: number; // minutes
  cost: number; // USD
  planType: string; // "PRO", "FREE", etc.
  callCount: number;
}

export interface ListBillingHistoryResponse {
  items: BillingEntry[];
  total: number;
  page: number;
  limit: number;
  totalPages: number;
}

// Billing Call Details interfaces
export interface CallDetail {
  callId: string;
  direction: string; // "IN" or "OUT"
  phoneNumber: string;
  startedAt: string; // ISO 8601 datetime string
  durationSec: number; // actual duration in seconds
  durationMin: number; // rounded up minutes for billing
  cost: number; // cost in USD ($0.02 per minute, rounded up)
  status: string; // call status
}

export interface MonthSummary {
  month: string; // "YYYY-MM" format
  callCount: number; // number of calls in this month
  totalUsage: number; // total minutes in this month
  totalCost: number; // total cost in this month
}

export interface ListBillingCallDetailsResponse {
  items: CallDetail[];
  total: number;
  page: number;
  limit: number;
  totalPages: number;
  totalCost: number; // total cost across all calls (or selected month)
  totalUsage: number; // total minutes across all calls (or selected month)
  monthSummary?: MonthSummary; // summary for selected month (if month filter is used)
  allMonths: MonthSummary[]; // summary for all months
}

// Export singleton instance
export const voiceAgentRpc = new VoiceAgentRPC();
export default voiceAgentRpc;
