import React, { Suspense } from 'react';
import {
  BrowserRouter as Router,
  Routes,
  Route,
  Navigate,
} from 'react-router-dom';

// Voice Agent pages
import Register from './pages/Register';
import VoiceAgentIndex from './pages/VoiceAgentIndex';
import UserProfile from './pages/UserProfile';
import AIAgentSubscription from './pages/AIAgentSubscription';
import AIAgentProSubscription from './pages/AIAgentProSubscription';
import CreateAgent from './pages/CreateAgent';
import VoiceAgentMain from './pages/VoiceAgentMain';
import CallHistory from './pages/CallHistory';
import BillingHistory from './pages/BillingHistory';
import PasswordProtection from './pages/PasswordProtection';
import ProtectedAccess from './components/ProtectedAccess';
import SubscriptionCancel from './pages/SubscriptionCancel';
import SubscriptionSuccess from './pages/SubscriptionSuccess';
import { VoiceAgentProvider } from './contexts/VoiceAgentContext';

/**
 * Voice Agent Application
 * Standalone app with password protection and all voice agent features
 */
const App = () => {
  return (
    <VoiceAgentProvider>
      <Router>
        <Suspense fallback={<div>Loading...</div>}>
          <Routes>
          {/* Password Protection - Entry Point */}
          <Route path="/access" element={<PasswordProtection />} />

          {/* Voice Agent Routes - Protected by Password Gate */}
          <Route
            path="/register"
            element={
              <ProtectedAccess>
                <Register />
              </ProtectedAccess>
            }
          />
          <Route
            path="/voice-agent"
            element={
              <ProtectedAccess>
                <VoiceAgentIndex />
              </ProtectedAccess>
            }
          />
          <Route
            path="/ai-agent-subscription"
            element={
              <ProtectedAccess>
                <AIAgentSubscription />
              </ProtectedAccess>
            }
          />
          <Route
            path="/ai-agent-pro-subscription"
            element={
              <ProtectedAccess>
                <AIAgentProSubscription />
              </ProtectedAccess>
            }
          />
          <Route
            path="/create-agent"
            element={
              <ProtectedAccess>
                <CreateAgent />
              </ProtectedAccess>
            }
          />
          <Route
            path="/voice-agent-main"
            element={
              <ProtectedAccess>
                <VoiceAgentMain />
              </ProtectedAccess>
            }
          />
          <Route
            path="/call-history/:callId"
            element={
              <ProtectedAccess>
                <CallHistory />
              </ProtectedAccess>
            }
          />
          <Route
            path="/user-profile"
            element={
              <ProtectedAccess>
                <UserProfile />
              </ProtectedAccess>
            }
          />
          <Route
            path="/billing-history"
            element={
              <ProtectedAccess>
                <BillingHistory />
              </ProtectedAccess>
            }
          />
          <Route
            path="/voice-agent/cancel"
            element={
              <ProtectedAccess>
                <SubscriptionCancel />
              </ProtectedAccess>
            }
          />
          <Route
            path="/voice-agent/success"
            element={
              <ProtectedAccess>
                <SubscriptionSuccess />
              </ProtectedAccess>
            }
          />
          <Route
            path="/business/cancel"
            element={
              <ProtectedAccess>
                <SubscriptionCancel />
              </ProtectedAccess>
            }
          />
          <Route
            path="/business/success"
            element={
              <ProtectedAccess>
                <SubscriptionSuccess />
              </ProtectedAccess>
            }
          />

          {/* Default Route - Redirect to Password Protection */}
          <Route path="*" element={<Navigate to="/access" replace />} />
          </Routes>
        </Suspense>
      </Router>
    </VoiceAgentProvider>
  );
};

export default App;
