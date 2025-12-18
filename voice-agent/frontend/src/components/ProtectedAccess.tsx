import React, { useEffect } from 'react';
import { Navigate, useLocation } from 'react-router-dom';

interface ProtectedAccessProps {
  children: React.ReactNode;
}

/**
 * Component to protect routes behind the password protection page.
 * Checks if user has passed the initial password gate.
 * 
 * If user navigates between protected routes, maintain access to prevent redirect loops.
 */
const ProtectedAccess: React.FC<ProtectedAccessProps> = ({ children }) => {
  const location = useLocation();
  
  useEffect(() => {
    // If user is on a protected route and sessionStorage is missing,
    // but they're navigating from another protected route, restore access
    const hasAccess = sessionStorage.getItem('siteAccessGranted') === 'true';
    if (!hasAccess) {
      // Check if we're coming from a protected route (user is already authenticated)
      const referrer = document.referrer;
      const isFromProtectedRoute = referrer && (
        referrer.includes('/voice-agent-main') ||
        referrer.includes('/create-agent') ||
        referrer.includes('/agent-settings') ||
        referrer.includes('/user-profile') ||
        referrer.includes('/call-history') ||
        referrer.includes('/voice-agent')
      );
      
      if (isFromProtectedRoute) {
        // User is navigating between protected routes, grant access
        sessionStorage.setItem('siteAccessGranted', 'true');
      }
    }
  }, [location.pathname]);

  const hasAccess = sessionStorage.getItem('siteAccessGranted') === 'true';

  if (!hasAccess) {
    return <Navigate to="/access" replace />;
  }

  return <>{children}</>;
};

export default ProtectedAccess;
