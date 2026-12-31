export interface paths {
    "/auth/config": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getAuthConfig"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/register": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["register"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/login": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["login"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/logout": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["logout"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/providers/{provider_id}/start": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["startProviderSignIn"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/providers/{provider_id}/callback": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get: operations["returnFromProvider"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getSignInAttempt"];
        put?: never;
        post?: never;
        delete: operations["dropSignInAttempt"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt/connect": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["connectWithPassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt/register": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["registerWithProvider"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt/code": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["finishSignInWithCode"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt/passkey/challenge": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["startSecondStepWithPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/attempt/passkey": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["finishSignInWithPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/passkey/challenge": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["startPasskeySignIn"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/invitations/preview": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["previewInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/invitations/accept": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["acceptInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/recovery-links/check": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["checkRecoveryLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/auth/recovery-links/use": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["useRecoveryLink"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getMe"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateMe"];
        trace?: never;
    };
    "/me/password": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["changePassword"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/providers": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listMyProviders"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/providers/{provider_id}/connect": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["connectMyProvider"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/providers/{provider_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["disconnectMyProvider"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/two-step": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getMyTwoStepSignIn"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/two-step/notices/seen": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["seeTwoStepNotices"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/two-step/authenticator-app": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["startAuthenticatorApp"];
        delete: operations["removeAuthenticatorApp"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/two-step/authenticator-app/confirm": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["confirmAuthenticatorApp"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/two-step/recovery-codes": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["createRecoveryCodes"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/passkeys/challenge": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["startPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/passkeys": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["addPasskey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/passkeys/{passkey_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                passkey_id: components["parameters"]["PasskeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["removePasskey"];
        options?: never;
        head?: never;
        patch: operations["renamePasskey"];
        trace?: never;
    };
    "/me/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listSessions"];
        put?: never;
        post?: never;
        delete: operations["endOtherSessions"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/me/sessions/{session_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                session_id: string;
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeSession"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listOrganizations"];
        put?: never;
        post: operations["createOrganization"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["getOrganization"];
        put?: never;
        post?: never;
        delete: operations["deleteOrganization"];
        options?: never;
        head?: never;
        patch: operations["updateOrganization"];
        trace?: never;
    };
    "/orgs/{org}/usage": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["getOrganizationUsage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/quota": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateOwnQuota"];
        trace?: never;
    };
    "/orgs/{org}/running-uploads": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listRunningUploads"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/running-uploads/end": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["endRunningUploads"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/roles": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listRoles"];
        put?: never;
        post: operations["createRole"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/roles/{role_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                role_id: components["parameters"]["RoleId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["deleteRole"];
        options?: never;
        head?: never;
        patch: operations["updateRole"];
        trace?: never;
    };
    "/orgs/{org}/members": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listMembers"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/members/{user_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["removeMember"];
        options?: never;
        head?: never;
        patch: operations["updateMember"];
        trace?: never;
    };
    "/orgs/{org}/members/{user_id}/access": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        get: operations["getMemberAccess"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/invitations": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listInvitations"];
        put?: never;
        post: operations["createInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/invitations/{invitation_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                invitation_id: string;
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeInvitation"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/teams": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listTeams"];
        put?: never;
        post: operations["createTeam"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/teams/{team_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        get: operations["getTeam"];
        put?: never;
        post?: never;
        delete: operations["deleteTeam"];
        options?: never;
        head?: never;
        patch: operations["updateTeam"];
        trace?: never;
    };
    "/orgs/{org}/teams/{team_id}/members": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        get: operations["listTeamMembers"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/teams/{team_id}/members/{user_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        get?: never;
        put: operations["addTeamMember"];
        post?: never;
        delete: operations["removeTeamMember"];
        options?: never;
        head?: never;
        patch: operations["setTeamLead"];
        trace?: never;
    };
    "/orgs/{org}/teams/{team_id}/projects": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        get: operations["listTeamProjects"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-account-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["getServiceAccountSettings"];
        put: operations["setServiceAccountSettings"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/key-notices": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listKeyNotices"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/key-notices/seen": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["seeKeyNotices"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listServiceAccounts"];
        put?: never;
        post: operations["createServiceAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get: operations["getServiceAccount"];
        put?: never;
        post?: never;
        delete: operations["deleteServiceAccount"];
        options?: never;
        head?: never;
        patch: operations["updateServiceAccount"];
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/disable": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["disableServiceAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/enable": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["enableServiceAccount"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/projects": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get: operations["listServiceAccountProjects"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/keys": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get: operations["listServiceAccountKeys"];
        put?: never;
        post: operations["createServiceAccountKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/keys/{api_key_id}/rotate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["rotateServiceAccountKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/keys/{api_key_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeServiceAccountKey"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/s3-keys": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        get: operations["listServiceAccountS3Keys"];
        put?: never;
        post: operations["createServiceAccountS3Key"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/s3-keys/{s3_key_id}/rotate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["rotateServiceAccountS3Key"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/service-accounts/{service_account_id}/s3-keys/{s3_key_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeServiceAccountS3Key"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/api-keys": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listApiKeys"];
        put?: never;
        post: operations["createApiKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/api-keys/{api_key_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeApiKey"];
        options?: never;
        head?: never;
        patch: operations["updateApiKey"];
        trace?: never;
    };
    "/orgs/{org}/api-keys/{api_key_id}/rotate": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["rotateApiKey"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/s3-keys": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listS3Keys"];
        put?: never;
        post: operations["createS3Key"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/s3-keys/{s3_key_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeS3Key"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/audit-events": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listAuditEvents"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/share-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["getOrganizationShareSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateOrganizationShareSettings"];
        trace?: never;
    };
    "/orgs/{org}/two-step": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["getTwoStepRequirement"];
        put: operations["setTwoStepRequirement"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        get: operations["listProjects"];
        put?: never;
        post: operations["createProject"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["getProject"];
        put?: never;
        post?: never;
        delete: operations["deleteProject"];
        options?: never;
        head?: never;
        patch: operations["updateProject"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/usage": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["getProjectUsage"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/quota": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateProjectQuota"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/access": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["listProjectAccess"];
        put?: never;
        post: operations["giveProjectAccess"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/access/{access_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                access_id: components["parameters"]["AccessId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["endProjectAccess"];
        options?: never;
        head?: never;
        patch: operations["changeProjectAccess"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/restricted-objects": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["listRestrictedObjects"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/share-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["getProjectShareSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateProjectShareSettings"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/shares": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["listShares"];
        put?: never;
        post: operations["createShare"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/shares/{share_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        get: operations["getShare"];
        put?: never;
        post?: never;
        delete: operations["revokeShare"];
        options?: never;
        head?: never;
        patch: operations["updateShare"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/shares/{share_id}/restore": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["restoreShare"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get: operations["listBuckets"];
        put?: never;
        post: operations["createBucket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/attached-buckets": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["attachBucket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/attached-buckets/test": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["testAttachment"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/attachment": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["reconnectAttachedBucket"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/attachment/sync": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["syncAttachedBucket"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["getBucket"];
        put?: never;
        post?: never;
        delete: operations["deleteBucket"];
        options?: never;
        head?: never;
        patch: operations["updateBucket"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/dependents": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["getBucketDependents"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/objects": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["listObjects"];
        put?: never;
        post?: never;
        delete: operations["deleteObject"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/objects/metadata": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["getObjectMetadata"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateObjectMetadata"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/objects/content": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["downloadObject"];
        put: operations["uploadObject"];
        post?: never;
        delete?: never;
        options?: never;
        head: operations["headObject"];
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/presign": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["presignObject"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/previews": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["previewObjects"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/shares": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["uploadShare"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/share-settings": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["getBucketShareSettings"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateBucketShareSettings"];
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/sharex-config": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["createShareXConfig"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/multipart-uploads": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        get: operations["listMultipartUploads"];
        put?: never;
        post: operations["createMultipartUpload"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/multipart-uploads/{upload_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
            };
            cookie?: never;
        };
        get: operations["getMultipartUpload"];
        put?: never;
        post?: never;
        delete: operations["abortMultipartUpload"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/multipart-uploads/{upload_id}/parts/{part_number}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
                part_number: number;
            };
            cookie?: never;
        };
        get?: never;
        put: operations["uploadPart"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/orgs/{org}/projects/{project}/buckets/{bucket}/multipart-uploads/{upload_id}/complete": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["completeMultipartUpload"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/abuse-reports": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["reportAbuse"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["findAccounts"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts/{account_id}/sessions": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["endAccountSessions"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts/{account_id}/two-step": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["resetTwoStepSignIn"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts/{account_id}/recovery-link": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["createRecoveryLink"];
        delete: operations["revokeRecoveryLink"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts/{account_id}/organization-limit": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put: operations["setAccountOrganizationLimit"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/accounts/{account_id}/instance-admin": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        get?: never;
        put: operations["setInstanceAdmin"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/invitations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listInstanceInvitations"];
        put?: never;
        post: operations["createInstanceInvitation"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/invitations/{invitation_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                invitation_id: string;
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["revokeInstanceInvitation"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/audit-events": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listInstanceAuditEvents"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/audit-settings": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getInstanceAuditSettings"];
        put: operations["setInstanceAuditSettings"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/authentication": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getAuthentication"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/authentication/providers": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["createIdentityProvider"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/authentication/providers/test": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["testIdentityProvider"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/authentication/providers/{provider_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get: operations["getIdentityProvider"];
        put?: never;
        post?: never;
        delete: operations["deleteIdentityProvider"];
        options?: never;
        head?: never;
        patch: operations["updateIdentityProvider"];
        trace?: never;
    };
    "/admin/authentication/providers/{provider_id}/test": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["testSavedIdentityProvider"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/organizations": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listOrganizationQuotas"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/organizations/{organization_id}/quota": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        get?: never;
        put: operations["setOrganizationQuota"];
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/organizations/{organization_id}/recount": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["recountOrganization"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/organizations/{organization_id}/running-uploads": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        get: operations["countRunningUploads"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/organizations/{organization_id}/running-uploads/end": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["endAllRunningUploads"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/summary": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getModerationSummary"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/cases": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listModerationCases"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/cases/{case_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                case_id: components["parameters"]["CaseId"];
            };
            cookie?: never;
        };
        get: operations["getModerationCase"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/cases/{case_id}/actions": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                case_id: components["parameters"]["CaseId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["actOnModerationCase"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/policy": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["getModerationPolicy"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch: operations["updateModerationPolicy"];
        trace?: never;
    };
    "/admin/moderation/policy/dry-run": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get?: never;
        put?: never;
        post: operations["dryRunModerationPolicy"];
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/scanners": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listScanners"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/suspensions": {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        get: operations["listSuspensions"];
        put?: never;
        post?: never;
        delete?: never;
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
    "/admin/moderation/suspensions/{organization_id}": {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        get?: never;
        put?: never;
        post?: never;
        delete: operations["liftSuspension"];
        options?: never;
        head?: never;
        patch?: never;
        trace?: never;
    };
}
export type webhooks = Record<string, never>;
export interface components {
    schemas: {
        Problem: {
            title: string;
            status: number;
            code: string;
            detail?: string;
            request_id: string;
            errors?: {
                field: string;
                detail: string;
            }[];
            notice?: string;
            sign_in_max_age_minutes?: number;
            current_case?: components["schemas"]["ModerationCaseDetail"];
            current_policy?: components["schemas"]["ModerationPolicy"];
            current_role?: components["schemas"]["Role"];
            current_organization?: components["schemas"]["InstanceOrganization"];
            current_usage?: components["schemas"]["StorageUse"];
            current_project?: components["schemas"]["ProjectUse"];
            current_bucket?: components["schemas"]["Bucket"];
            current_suspension?: components["schemas"]["Suspension"];
        };
        Sha256: string;
        Slug: string;
        BucketName: string;
        ObjectKey: string;
        DisplayName: string;
        Metadata: {
            [key: string]: string;
        };
        Permission: "org:read" | "org:update" | "org:delete" | "member:read" | "member:manage" | "api_key:read" | "api_key:create" | "api_key:revoke" | "audit:read" | "project:create" | "project:read" | "project:update" | "project:delete" | "bucket:create" | "bucket:read" | "bucket:update" | "bucket:delete" | "object:read" | "object:write" | "object:delete" | "shares.create" | "shares.read.own" | "shares.read.all" | "shares.update.own" | "shares.update.all" | "shares.revoke.own" | "shares.revoke.all" | "shares.settings.manage" | "org.security.manage" | "role:manage" | "team:manage" | "project:grant" | "service_account:manage" | "quota:manage";
        Scope: "org:read" | "org:update" | "member:read" | "api_key:read" | "audit:read" | "project:create" | "project:read" | "project:update" | "project:delete" | "bucket:create" | "bucket:read" | "bucket:update" | "bucket:delete" | "object:read" | "object:write" | "object:delete" | "shares.create" | "shares.read.own" | "shares.read.all" | "shares.update.own" | "shares.update.all" | "shares.revoke.own" | "shares.revoke.all";
        ServiceAccountScope: "org:read" | "org:update" | "member:read" | "api_key:read" | "audit:read" | "project:create" | "project:read" | "project:update" | "project:delete" | "bucket:create" | "bucket:read" | "bucket:update" | "bucket:delete" | "object:read" | "object:write" | "object:delete" | "shares.create" | "shares.read.own" | "shares.read.all" | "shares.update.own" | "shares.update.all" | "shares.revoke.own" | "shares.revoke.all" | "member:manage" | "role:manage" | "team:manage" | "project:grant";
        NextCursor: string | null;
        AuthConfig: {
            registration: "open" | "invite_only" | "setup";
            password_min_length: number;
            content_origin: string | null;
            max_upload_bytes: number;
            public_sharing: {
                public_links: boolean;
                signed_links: boolean;
            };
            s3: components["schemas"]["S3Access"] | null;
            oidc_providers: components["schemas"]["SignInProvider"][];
            passkeys: boolean;
        };
        RegisterRequest: {
            email: string;
            password: string;
            name: components["schemas"]["DisplayName"];
            setup_token?: string;
            invitation_token?: string;
        };
        LoginRequest: {
            email: string;
            password: string;
            end_other_sessions?: components["schemas"]["EndOtherSessions"];
        };
        EndOtherSessions: boolean;
        SignInProvider: {
            id: string;
            name: string;
        };
        StartProviderSignInRequest: {
            invitation_token?: string;
            end_other_sessions?: components["schemas"]["EndOtherSessions"];
        };
        ProviderDeparture: {
            authorization_url: string;
        };
        RegisterWithProviderRequest: {
            name: components["schemas"]["DisplayName"];
        };
        SignInAttempt: {
            step: "none" | "connect" | "connected" | "refused" | "signed_in" | "second_step";
            reason: ("cancelled" | "provider_failed" | "email_unverified" | "account_disabled" | "connected_elsewhere" | "already_connected" | "signed_out" | "sign_in_not_recent" | "invitation_invalid" | "invitation_for_another_email") | null;
            notice: string | null;
            provider: components["schemas"]["SignInProvider"] | null;
            reported: {
                email: string;
                name: string;
            } | null;
            may_register: boolean;
            second_step: {
                methods: components["schemas"]["SecondStepMethod"][];
            } | null;
        };
        SecondStepMethod: "authenticator_app" | "passkey" | "recovery_code";
        SignInCodeRequest: {
            method: "authenticator_app" | "recovery_code";
            code: string;
        };
        PasskeyChallenge: {
            options: {
                [key: string]: unknown;
            };
        };
        PasskeyCredential: {
            [key: string]: unknown;
        };
        PasskeySignInRequest: {
            credential: components["schemas"]["PasskeyCredential"];
            end_other_sessions?: components["schemas"]["EndOtherSessions"];
        };
        TwoStepSignIn: {
            on: boolean;
            authenticator_app: {
                added_at: string;
                last_used_at: string | null;
                can_remove: boolean;
            } | null;
            passkeys: components["schemas"]["Passkey"][];
            recovery_codes: {
                left: number;
                total: number;
                created_at: string;
            } | null;
            required_by: {
                id: string;
                slug: string;
                name: string;
            }[];
            used_recovery_code: boolean;
            wrong_codes: {
                at: string;
                ip: string | null;
                user_agent: string;
            } | null;
            reset_at: string | null;
            reset_by: "administrator" | "recovery_link" | null;
            sessions_ended_at: string | null;
            notice_pending: boolean;
        };
        Passkey: {
            id: string;
            name: string;
            created_at: string;
            last_used_at: string | null;
            usable: boolean;
            can_remove: boolean;
        };
        AuthenticatorAppSetup: {
            key: string;
            uri: string;
            qr_code: string;
            account: string;
            issuer: string;
            expires_at: string;
        };
        ConfirmAuthenticatorAppRequest: {
            code: string;
        };
        RecoveryCodes: string[];
        NewRecoveryCodes: {
            recovery_codes: components["schemas"]["RecoveryCodes"];
        };
        SignInMethodAdded: {
            recovery_codes: components["schemas"]["RecoveryCodes"] | null;
            ended_sessions: number;
        };
        SessionsEnded: {
            ended_sessions: number;
        };
        SeeTwoStepNoticesRequest: {
            through: string;
        };
        SignInMethodRemoved: {
            ended_sessions: number;
        };
        AddPasskeyRequest: {
            name: components["schemas"]["DisplayName"];
            credential: components["schemas"]["PasskeyCredential"];
        };
        RenamePasskeyRequest: {
            name: components["schemas"]["DisplayName"];
        };
        PasskeyAdded: {
            passkey: components["schemas"]["Passkey"];
            recovery_codes: components["schemas"]["RecoveryCodes"] | null;
            ended_sessions: number;
        };
        TwoStepRequirement: {
            required: boolean;
            since: string | null;
            required_by: {
                id: string;
                name: string;
            } | null;
            provider_sign_in_counts: boolean;
            members: components["schemas"]["TwoStepMembers"] | null;
        };
        TwoStepMembers: {
            total: number;
            using: number;
            without: components["schemas"]["Member"][];
            own_two_step: boolean;
            review: string;
        };
        SetTwoStepRequirementRequest: {
            required: boolean;
            review?: string;
        };
        Account: {
            id: string;
            email: string;
            name: string;
            instance_admin: boolean;
            disabled: boolean;
            two_step: boolean;
            created_at: string;
            recovery_link_expires_at: string | null;
            organizations_created: number;
            organization_limit: number;
            organization_limit_override: number | null;
            organization_limit_default: number;
        };
        CreatedRecoveryLink: {
            url: string;
            expires_at: string;
        };
        RecoveryTokenRequest: {
            token: string;
        };
        UseRecoveryLinkRequest: {
            token: string;
            new_password: string;
        };
        SetOrganizationLimitRequest: {
            organization_limit: number | null;
        };
        SetInstanceAdminRequest: {
            instance_admin: boolean;
        };
        AccountList: {
            data: components["schemas"]["Account"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        MyProvider: {
            id: string;
            name: string;
            enabled: boolean;
            connection: {
                email: string;
                connected_at: string;
                last_used_at: string | null;
            } | null;
            can_disconnect: boolean;
        };
        MyProviderList: {
            data: components["schemas"]["MyProvider"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        IdentityProviderKind: "oidc" | "google";
        IdentityProviderName: string;
        IdentityProviderClientId: string;
        IdentityProviderClientSecret: string;
        IdentityProviderConnection: {
            kind: components["schemas"]["IdentityProviderKind"];
            issuer?: string;
            client_id: components["schemas"]["IdentityProviderClientId"];
            client_secret: components["schemas"]["IdentityProviderClientSecret"];
        };
        CreateIdentityProviderRequest: {
            id: string;
            name: components["schemas"]["IdentityProviderName"];
            kind: components["schemas"]["IdentityProviderKind"];
            issuer?: string;
            client_id: components["schemas"]["IdentityProviderClientId"];
            client_secret: components["schemas"]["IdentityProviderClientSecret"];
        };
        UpdateIdentityProviderRequest: {
            name?: components["schemas"]["IdentityProviderName"];
            client_id?: components["schemas"]["IdentityProviderClientId"];
            client_secret?: components["schemas"]["IdentityProviderClientSecret"];
            enabled?: boolean;
        };
        IdentityProvider: {
            id: string;
            kind: components["schemas"]["IdentityProviderKind"];
            name: string;
            issuer: string;
            client_id: string;
            enabled: boolean;
            redirect_url: string;
            requires_auth_time: boolean;
            accounts: number;
            accounts_without_another_way: number;
            last_sign_in_at: string | null;
            created_at: string;
            updated_at: string;
        };
        Authentication: {
            registration: {
                configured: "open" | "invite_only";
                effective: "open" | "invite_only";
                missing: string[];
            };
            password: {
                accounts: number;
            };
            passkeys: {
                available: boolean;
                accounts: number;
                last_sign_in_at: string | null;
            };
            providers: components["schemas"]["IdentityProvider"][];
            new_provider: {
                id: string;
                redirect_url: string;
            };
        };
        IdentityProviderTest: {
            checks: {
                name: "read_discovery" | "read_keys" | "check_client";
                result: "passed" | "failed" | "not_run";
                reason: ("unreachable" | "private_address" | "issuer_mismatch" | "unusable_endpoints" | "pkce_unsupported" | "client_auth_unknown" | "no_signing_keys" | "client_refused" | "client_not_checked") | null;
                detail: string | null;
            }[];
        };
        UpdateMeRequest: {
            name: components["schemas"]["DisplayName"];
        };
        ChangePasswordRequest: {
            current_password?: string;
            new_password: string;
        };
        User: {
            id: string;
            email: string;
            name: string;
            instance_admin: boolean;
            created_at: string;
            password_changed_at: string | null;
            password_from_recovery_link: boolean;
        };
        Me: {
            authenticated_with: "session" | "api_key";
            user: components["schemas"]["User"];
            organization_limit: {
                created: number;
                limit: number;
            } | null;
            organizations: {
                organization: components["schemas"]["Organization"];
                two_step_setup_needed: boolean;
                role: components["schemas"]["RoleRef"];
                permissions: components["schemas"]["Permission"][];
            }[];
        };
        Session: {
            id: string;
            current: boolean;
            ip: string | null;
            user_agent: string;
            created_at: string;
            last_seen_at: string;
            expires_at: string;
        };
        SessionList: {
            data: components["schemas"]["Session"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreateOrganizationRequest: {
            name: components["schemas"]["DisplayName"];
            slug: components["schemas"]["Slug"];
        };
        UpdateOrganizationRequest: {
            name: components["schemas"]["DisplayName"];
        };
        Organization: {
            id: string;
            slug: string;
            name: string;
            kind: "personal" | "team";
            suspended: boolean;
            suspension_notice: string | null;
            requires_two_step: boolean;
            quota_state: components["schemas"]["QuotaState"];
            bytes_notice_percent: components["schemas"]["QuotaNoticePercent"];
            objects_notice_percent: components["schemas"]["QuotaNoticePercent"];
            created_at: string;
        };
        QuotaState: "no_limit" | "ok" | "near_limit" | "reached";
        QuotaNoticePercent: number | null;
        NoticePercents: number[];
        StorageUse: {
            quota_bytes: number | null;
            quota_objects: number | null;
            instance_quota_bytes: number | null;
            instance_quota_objects: number | null;
            limit_bytes: number | null;
            limit_objects: number | null;
            used_bytes: number;
            reserved_bytes: number;
            deleting_bytes: number;
            object_count: number;
            reserved_objects: number;
            quota_state: components["schemas"]["QuotaState"];
            bytes_notice_percent: components["schemas"]["QuotaNoticePercent"];
            objects_notice_percent: components["schemas"]["QuotaNoticePercent"];
        };
        ProjectUse: {
            id: string;
            slug: string;
            name: string;
            bucket_count: number;
            quota_bytes: number | null;
            quota_objects: number | null;
            used_bytes: number;
            reserved_bytes: number;
            deleting_bytes: number;
            object_count: number;
            reserved_objects: number;
            quota_state: components["schemas"]["QuotaState"];
            bytes_notice_percent: components["schemas"]["QuotaNoticePercent"];
            objects_notice_percent: components["schemas"]["QuotaNoticePercent"];
        };
        OrganizationUsage: {
            total: components["schemas"]["StorageUse"];
            project_count: number;
            notice_percents: components["schemas"]["NoticePercents"];
            data: components["schemas"]["ProjectUse"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        InstanceOrganization: {
            id: string;
            slug: string;
            name: string;
            kind: "personal" | "team";
            owners: {
                user_id: string;
                name: string;
            }[];
            suspended: boolean;
            project_count: number;
            quota_bytes: number | null;
            quota_objects: number | null;
            limit_bytes: number | null;
            limit_objects: number | null;
            used_bytes: number;
            reserved_bytes: number;
            deleting_bytes: number;
            object_count: number;
            reserved_objects: number;
            quota_state: components["schemas"]["QuotaState"];
            bytes_notice_percent: components["schemas"]["QuotaNoticePercent"];
            objects_notice_percent: components["schemas"]["QuotaNoticePercent"];
            created_at: string;
        };
        InstanceOrganizationList: {
            defaults: {
                organization: components["schemas"]["DefaultQuota"];
                personal: components["schemas"]["DefaultQuota"];
            };
            notice_percents: components["schemas"]["NoticePercents"];
            organizations_per_account: number;
            data: components["schemas"]["InstanceOrganization"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        DefaultQuota: {
            quota_bytes: number | null;
            quota_objects: number | null;
        };
        UpdateQuotaRequest: {
            quota_bytes?: number | null;
            quota_objects?: number | null;
            expected_quota_bytes?: number | null;
            expected_quota_objects?: number | null;
        };
        SetOrganizationQuotaRequest: {
            quota_bytes: number | null;
            quota_objects: number | null;
            expected_quota_bytes: number | null;
            expected_quota_objects: number | null;
        };
        HeldByUploads: {
            uploads: number;
            held_bytes: number;
            held_objects: number;
        };
        RunningUpload: {
            id: string;
            project: null | {
                id: string;
                slug: string;
                name: string;
            };
            bucket: null | {
                id: string;
                name: string;
            };
            key: string | null;
            part_number: number | null;
            held_bytes: number;
            held_objects: number;
            received_bytes: number;
            started_at: string;
            last_progress_at: string;
            sent_by: null | components["schemas"]["AuditActor"];
            used_key: null | {
                id: string;
                name: string;
                prefix: string | null;
                owner: string | null;
            };
        };
        RunningUploadList: {
            total: components["schemas"]["HeldByUploads"];
            data: components["schemas"]["RunningUpload"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        EndRunningUploadsRequest: {
            ids: string[];
        };
        EndedUploads: {
            ended: string[];
            not_running: string[];
            total: components["schemas"]["HeldByUploads"];
        };
        OrganizationRecount: {
            organization: components["schemas"]["InstanceOrganization"];
            buckets_counted: number;
            buckets_corrected: number;
        };
        OrganizationList: {
            data: components["schemas"]["Organization"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        RoleRef: {
            id: string;
            key: string;
            name: string;
        };
        Role: {
            id: string;
            key: string;
            name: string;
            description: string;
            built_in: boolean;
            holders: {
                members: number;
                teams: number;
                service_accounts: number;
            };
            assigned: number;
            updated_at: string;
            permissions: components["schemas"]["Permission"][];
        };
        RoleList: {
            data: components["schemas"]["Role"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreateRoleRequest: {
            name: components["schemas"]["DisplayName"];
            description: string;
            permissions: components["schemas"]["Permission"][];
        };
        UpdateRoleRequest: {
            expected_updated_at: string;
            name?: components["schemas"]["DisplayName"];
            description?: string;
            permissions?: components["schemas"]["Permission"][];
        };
        CreateTeamRequest: {
            name: components["schemas"]["DisplayName"];
            description: string;
        };
        UpdateTeamRequest: {
            name?: components["schemas"]["DisplayName"];
            description?: string;
        };
        Team: {
            id: string;
            name: string;
            description: string;
            member_count: number;
            project_count: number;
            created_at: string;
            you_lead: boolean;
        };
        TeamList: {
            data: components["schemas"]["Team"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        TeamMember: {
            user_id: string;
            email: string;
            name: string;
            added_at: string;
            lead: boolean;
        };
        SetTeamLeadRequest: {
            lead: boolean;
        };
        TeamMemberList: {
            data: components["schemas"]["TeamMember"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        HolderType: "team" | "member" | "service_account";
        ProjectAccess: {
            id: string;
            holder: {
                type: components["schemas"]["HolderType"];
                id: string;
                name: string;
            };
            role: components["schemas"]["RoleRef"];
            created_at: string;
        };
        ProjectAccessList: {
            data: components["schemas"]["ProjectAccess"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        GiveProjectAccessRequest: {
            holder: {
                type: components["schemas"]["HolderType"];
                id: string;
            };
            role_id: string;
        };
        ChangeProjectAccessRequest: {
            role_id: string;
        };
        HolderAccess: {
            id: string;
            project: {
                id: string;
                slug: string;
                name: string;
            };
            role: components["schemas"]["RoleRef"];
            team: {
                id: string;
                name: string;
            } | null;
            created_at: string;
        };
        MemberAccess: {
            role: components["schemas"]["RoleRef"];
            data: components["schemas"]["HolderAccess"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        HolderAccessList: {
            data: components["schemas"]["HolderAccess"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreateServiceAccountRequest: {
            name: components["schemas"]["DisplayName"];
            description: string;
            role_id: string;
        };
        UpdateServiceAccountRequest: {
            name?: components["schemas"]["DisplayName"];
            description?: string;
            role_id?: string;
        };
        ServiceAccount: {
            id: string;
            name: string;
            description: string;
            role: components["schemas"]["RoleRef"];
            working_key_count: number;
            working_s3_key_count: number;
            project_count: number;
            last_used_at: string | null;
            disabled_at: string | null;
            created_at: string;
        };
        ServiceAccountList: {
            data: components["schemas"]["ServiceAccount"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreateServiceAccountKeyRequest: {
            name: components["schemas"]["DisplayName"];
            scopes: components["schemas"]["ServiceAccountScope"][];
            project_id?: string | null;
            bucket_id?: string | null;
            expires_at?: components["schemas"]["ServiceAccountKeyEnd"];
        };
        ServiceAccountKeyEnd: string;
        ServiceAccountSettings: {
            max_key_lifetime_days: number;
            default_key_lifetime_days: number;
        };
        SetServiceAccountSettingsRequest: {
            max_key_lifetime_days: number;
        };
        KeyNotice: {
            kind: "api_key" | "s3_key";
            key: {
                id: string;
                name: string;
            };
            service_account: {
                id: string;
                name: string;
            };
            expires_at: string;
            noticed_at: string;
            seen: boolean;
        };
        KeyNoticeList: {
            data: components["schemas"]["KeyNotice"][];
            next_cursor: components["schemas"]["NextCursor"];
            unseen: number;
        };
        SeeKeyNoticesRequest: {
            through: string;
        };
        RotateServiceAccountKeyRequest: {
            grace_period_seconds: number;
            expires_at?: components["schemas"]["ServiceAccountKeyEnd"];
        };
        PreviousSecretEnd: string | null;
        ServiceAccountKey: {
            id: string;
            name: string;
            prefix: string;
            scopes: components["schemas"]["ServiceAccountScope"][];
            project_id: string | null;
            bucket_id: string | null;
            created_by: {
                id: string;
                name: string;
            };
            created_at: string;
            expires_at: string;
            last_used_at: string | null;
            revoked_at: string | null;
            expires_soon: boolean;
            previous_secret_expires_at: components["schemas"]["PreviousSecretEnd"];
            share_expires_in_seconds: null;
        };
        ServiceAccountKeyList: {
            data: components["schemas"]["ServiceAccountKey"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedServiceAccountKey: {
            api_key: components["schemas"]["ServiceAccountKey"];
            token: string;
        };
        Member: {
            user_id: string;
            email: string;
            name: string;
            role: components["schemas"]["RoleRef"];
            joined_at: string;
            two_step: ("on" | "off" | "shut_out") | null;
        };
        MemberList: {
            data: components["schemas"]["Member"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        UpdateMemberRequest: {
            role_id: string;
        };
        CreateInvitationRequest: {
            email: string;
            role_id: string;
        };
        Invitation: {
            id: string;
            email: string;
            role: components["schemas"]["RoleRef"];
            invited_by: string;
            created_at: string;
            expires_at: string;
        };
        InvitationList: {
            data: components["schemas"]["Invitation"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedInvitation: {
            invitation: components["schemas"]["Invitation"];
            token: string;
            url: string;
        };
        CreateInstanceInvitationRequest: {
            email: string;
        };
        InstanceInvitation: {
            id: string;
            email: string;
            invited_by: string;
            created_at: string;
            expires_at: string;
        };
        InstanceInvitationList: {
            data: components["schemas"]["InstanceInvitation"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedInstanceInvitation: {
            invitation: components["schemas"]["InstanceInvitation"];
            token: string;
            url: string;
        };
        InvitationTokenRequest: {
            token: string;
        };
        InvitationPreview: {
            organization_name: string | null;
            email: string;
            role_name: string | null;
            account_exists: boolean;
            requires_two_step: boolean;
            expires_at: string;
        };
        CreateApiKeyRequest: {
            name: components["schemas"]["DisplayName"];
            scopes: components["schemas"]["Scope"][];
            project_id?: string | null;
            bucket_id?: string | null;
            expires_at: string | null;
            share_expires_in_seconds?: components["schemas"]["ApiKeyShareLifetime"];
        };
        UpdateApiKeyRequest: {
            share_expires_in_seconds: components["schemas"]["ApiKeyShareLifetime"];
        };
        ApiKeyShareLifetime: number | null;
        RotateApiKeyRequest: {
            grace_period_seconds: number;
        };
        ApiKey: {
            id: string;
            name: string;
            prefix: string;
            scopes: components["schemas"]["Scope"][];
            project_id: string | null;
            bucket_id: string | null;
            created_by: {
                id: string;
                name: string;
            };
            created_at: string;
            expires_at: string | null;
            last_used_at: string | null;
            revoked_at: string | null;
            expires_soon: boolean;
            previous_secret_expires_at: components["schemas"]["PreviousSecretEnd"];
            share_expires_in_seconds: components["schemas"]["ApiKeyShareLifetime"];
        };
        ApiKeyList: {
            data: components["schemas"]["ApiKey"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedApiKey: {
            api_key: components["schemas"]["ApiKey"];
            token: string;
        };
        S3Scope: "bucket:read" | "object:read" | "object:write" | "object:delete";
        CreateS3KeyRequest: {
            name: components["schemas"]["DisplayName"];
            scopes: components["schemas"]["S3Scope"][];
            project_id?: string | null;
            bucket_id?: string | null;
            expires_at: string | null;
        };
        S3Key: {
            id: string;
            name: string;
            access_key_id: string;
            scopes: components["schemas"]["S3Scope"][];
            project_id: string | null;
            bucket_id: string | null;
            prefix: null;
            created_by: {
                id: string;
                name: string;
            };
            created_at: string;
            expires_at: string | null;
            last_used_at: string | null;
            revoked_at: string | null;
            expires_soon: boolean;
            previous_secret_expires_at: components["schemas"]["PreviousSecretEnd"];
        };
        S3Access: {
            endpoint: string;
            region: string;
            addressing: "path";
        };
        S3KeyList: {
            data: components["schemas"]["S3Key"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedS3Key: {
            s3_key: components["schemas"]["S3Key"];
            secret_access_key: string;
            s3: components["schemas"]["S3Access"];
        };
        ServiceAccountS3Scope: "object:list" | "object:read" | "object:write" | "object:delete";
        CreateServiceAccountS3KeyRequest: {
            name: components["schemas"]["DisplayName"];
            scopes: components["schemas"]["ServiceAccountS3Scope"][];
            bucket_id: string;
            prefix?: string | null;
            expires_at?: components["schemas"]["ServiceAccountKeyEnd"];
        };
        ServiceAccountS3Key: {
            id: string;
            name: string;
            access_key_id: string;
            scopes: components["schemas"]["ServiceAccountS3Scope"][];
            project_id: string;
            bucket_id: string;
            prefix: string | null;
            created_by: {
                id: string;
                name: string;
            };
            created_at: string;
            expires_at: string;
            last_used_at: string | null;
            revoked_at: string | null;
            expires_soon: boolean;
            previous_secret_expires_at: components["schemas"]["PreviousSecretEnd"];
        };
        ServiceAccountS3KeyList: {
            data: components["schemas"]["ServiceAccountS3Key"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreatedServiceAccountS3Key: {
            s3_key: components["schemas"]["ServiceAccountS3Key"];
            secret_access_key: string;
            s3: components["schemas"]["S3Access"];
        };
        CreateProjectRequest: {
            name: components["schemas"]["DisplayName"];
            slug: components["schemas"]["Slug"];
            description: string;
        };
        UpdateProjectRequest: {
            name?: components["schemas"]["DisplayName"];
            description?: string;
        };
        Project: {
            id: string;
            organization_id: string;
            slug: string;
            name: string;
            description: string;
            created_at: string;
            updated_at: string;
            permissions: components["schemas"]["Permission"][];
        };
        ProjectList: {
            data: components["schemas"]["Project"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        Visibility: "private" | "public";
        CreateBucketRequest: {
            name: components["schemas"]["BucketName"];
            visibility: components["schemas"]["Visibility"];
            quota_bytes?: number | null;
            quota_objects?: number | null;
        };
        UpdateBucketRequest: {
            visibility?: components["schemas"]["Visibility"];
            quota_bytes?: number | null;
            quota_objects?: number | null;
            expected_quota_bytes?: number | null;
            expected_quota_objects?: number | null;
        };
        StorageCredentials: {
            access_key_id: string;
            secret_access_key: string;
        };
        AttachBucketRequest: {
            name: components["schemas"]["BucketName"];
            endpoint: string;
            region: string;
            bucket: string;
            prefix: string;
            path_style: boolean;
            access_key_id: string;
            secret_access_key: string;
        };
        AttachmentRefusal: "endpoint_unavailable" | "access_denied" | "bucket_not_found" | "wrong_region" | "read_refused";
        AttachmentTest: {
            checks: {
                name: "reach_endpoint" | "list_bucket" | "read_object";
                result: "passed" | "failed" | "not_run";
                reason: components["schemas"]["AttachmentRefusal"] | null;
                detail: string | null;
            }[];
        };
        BucketDependents: {
            s3_keys: number;
            api_keys: number;
            share_links: number;
        };
        BucketAttachment: {
            endpoint: string;
            region: string;
            bucket: string;
            prefix: string;
            path_style: boolean;
            access_key_hint: string;
            trusted: boolean;
            shareable: boolean;
            sync_state: "pending" | "syncing" | "ready" | "failed";
            last_error: "endpoint_unavailable" | "access_denied" | "bucket_not_found" | "wrong_region" | "too_many_objects" | "too_slow" | "credentials_unreadable" | null;
            synced_at: string | null;
            last_attempt_at: string | null;
            found_objects: number;
            skipped_objects: number;
        };
        Bucket: {
            id: string;
            project_id: string;
            name: string;
            visibility: components["schemas"]["Visibility"];
            quota_bytes: number | null;
            quota_objects: number | null;
            used_bytes: number;
            reserved_bytes: number;
            deleting_bytes: number;
            object_count: number;
            reserved_objects: number;
            quota_state: components["schemas"]["QuotaState"];
            bytes_notice_percent: components["schemas"]["QuotaNoticePercent"];
            objects_notice_percent: components["schemas"]["QuotaNoticePercent"];
            public_base_url: string | null;
            attachment: components["schemas"]["BucketAttachment"] | null;
            created_at: string;
            updated_at: string;
        };
        BucketList: {
            data: components["schemas"]["Bucket"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        Object: {
            id: string;
            key: string;
            size: number;
            content_type: string;
            etag: string;
            checksum_sha256: string | null;
            checksum_type: "full" | "composite" | "unknown";
            cache_control: string | null;
            metadata: components["schemas"]["Metadata"];
            public_url: string | null;
            moderation_state: components["schemas"]["ModerationState"];
            moderation_notice: string | null;
            created_at: string;
            updated_at: string;
        };
        RestrictedObjectList: {
            data: {
                bucket_id: string;
                bucket_name: string;
                object: components["schemas"]["Object"];
            }[];
            next_cursor: components["schemas"]["NextCursor"];
        };
        ObjectList: {
            data: components["schemas"]["Object"][];
            prefixes: string[];
            next_cursor: components["schemas"]["NextCursor"];
        };
        UpdateObjectRequest: {
            content_type?: string;
            cache_control?: string | null;
            metadata?: components["schemas"]["Metadata"];
        };
        PresignRequest: {
            method: "GET" | "PUT";
            key: components["schemas"]["ObjectKey"];
            expires_in_seconds: number;
            content_type?: string;
            max_size_bytes?: number;
        };
        PresignedUrl: {
            url: string;
            method: "GET" | "PUT";
            headers: {
                [key: string]: string;
            };
            expires_at: string;
        };
        PreviewRequest: {
            keys: components["schemas"]["ObjectKey"][];
        };
        PreviewList: {
            expires_at: string;
            session: {
                url: string;
                token: string;
            };
            data: {
                key: string;
                url: string | null;
            }[];
        };
        CreateMultipartUploadRequest: {
            key: components["schemas"]["ObjectKey"];
            content_type?: string;
            cache_control?: string | null;
            metadata?: components["schemas"]["Metadata"];
        };
        MultipartUpload: {
            id: string;
            key: string;
            content_type: string;
            created_at: string;
            expires_at: string;
        };
        MultipartUploadList: {
            data: components["schemas"]["MultipartUpload"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        UploadedPart: {
            number: number;
            size: number;
            checksum_sha256: components["schemas"]["Sha256"];
            uploaded_at: string;
        };
        MultipartUploadDetail: {
            upload: components["schemas"]["MultipartUpload"];
            parts: components["schemas"]["UploadedPart"][];
        };
        CompleteMultipartUploadRequest: {
            parts: {
                number: number;
                checksum_sha256: components["schemas"]["Sha256"];
            }[];
        };
        ShareVisibility: "public" | "password" | "members";
        ShareNaming: "random" | "original";
        ShareFolder: string;
        ShareDatePattern: "none" | "YYYY-MM" | "YYYY-MM-DD" | "YYYY/MM" | "YYYY/MM/DD";
        ShareLifetime: number;
        ShareSettingsValues: {
            default_bucket_id: string | null;
            default_expires_in_seconds: components["schemas"]["ShareLifetime"] | null;
            max_expires_in_seconds: components["schemas"]["ShareLifetime"] | null;
            visibility: components["schemas"]["ShareVisibility"] | null;
            require_password: boolean | null;
            naming: components["schemas"]["ShareNaming"] | null;
            folder: components["schemas"]["ShareFolder"] | null;
            date_pattern: components["schemas"]["ShareDatePattern"] | null;
            projects_may_override: boolean | null;
            members_may_override: boolean | null;
            require_revocable_links: boolean | null;
            share_attached_files: boolean | null;
        };
        UpdateShareSettingsRequest: {
            default_bucket_id?: string | null;
            default_expires_in_seconds?: components["schemas"]["ShareLifetime"] | null;
            max_expires_in_seconds?: components["schemas"]["ShareLifetime"] | null;
            visibility?: components["schemas"]["ShareVisibility"] | null;
            require_password?: boolean | null;
            naming?: components["schemas"]["ShareNaming"] | null;
            folder?: components["schemas"]["ShareFolder"] | null;
            date_pattern?: components["schemas"]["ShareDatePattern"] | null;
            projects_may_override?: boolean | null;
            members_may_override?: boolean | null;
            require_revocable_links?: boolean | null;
            share_attached_files?: boolean | null;
        };
        EffectiveShareSettings: {
            default_bucket_id: string | null;
            default_expires_in_seconds: components["schemas"]["ShareLifetime"];
            max_expires_in_seconds: components["schemas"]["ShareLifetime"];
            visibility: components["schemas"]["ShareVisibility"];
            require_password: boolean;
            naming: components["schemas"]["ShareNaming"];
            folder: components["schemas"]["ShareFolder"];
            date_pattern: components["schemas"]["ShareDatePattern"];
            projects_may_override: boolean;
            members_may_override: boolean;
            require_revocable_links: boolean;
            share_attached_files: boolean;
        };
        ShareSettings: {
            settings: components["schemas"]["ShareSettingsValues"];
            effective: components["schemas"]["EffectiveShareSettings"];
            sources: {
                [key: string]: "default" | "organization" | "project" | "bucket" | "api_key";
            };
            updated_at: string | null;
        };
        ShareEmbed: {
            title?: string | null;
            description?: string | null;
            color?: string | null;
        } | null;
        SharePassword: string | null;
        ShareStatus: "active" | "expired" | "limit_reached" | "revoked" | "file_deleted";
        Share: {
            id: string;
            url: string;
            file_url: string;
            status: components["schemas"]["ShareStatus"];
            reach: components["schemas"]["ShareReach"];
            bucket_id: string;
            bucket_name: string;
            key: string;
            file: {
                size: number;
                content_type: string;
                moderation_state: components["schemas"]["ModerationState"];
            } | null;
            password_protected: boolean;
            expires_at: string | null;
            max_downloads: number | null;
            downloads: number;
            last_downloaded_at: string | null;
            show_sender: boolean;
            embed: components["schemas"]["ShareEmbed"];
            owner: components["schemas"]["SharePerson"] | null;
            created_by: components["schemas"]["AuditActor"] | null;
            created_at: string;
            revoked_at: string | null;
            revoked_by: components["schemas"]["SharePerson"] | null;
        };
        SharePerson: {
            id: string;
            name: string;
        };
        ShareReach: "open" | "awaiting_scan" | "scan_delayed" | "under_review" | "quarantined" | "members_only" | "sharing_closed" | "ended";
        ShareList: {
            data: components["schemas"]["Share"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        CreateShareRequest: {
            bucket_id?: string;
            key: components["schemas"]["ObjectKey"];
            visibility?: components["schemas"]["ShareVisibility"];
            password?: components["schemas"]["SharePassword"];
            expires_at?: string | null;
            max_downloads?: number | null;
            show_sender: boolean;
            embed?: components["schemas"]["ShareEmbed"];
        };
        UpdateShareRequest: {
            password?: components["schemas"]["SharePassword"];
            expires_at?: string | null;
            max_downloads?: number | null;
            show_sender?: boolean;
            embed?: components["schemas"]["ShareEmbed"];
        };
        UploadedShare: {
            url: string;
            share: components["schemas"]["Share"] | null;
            object: components["schemas"]["Object"];
        };
        CreateShareXConfigRequest: {
            name: components["schemas"]["DisplayName"];
            expires_at: string | null;
            upload?: {
                visibility?: components["schemas"]["ShareVisibility"];
                naming?: components["schemas"]["ShareNaming"];
                folder?: components["schemas"]["ShareFolder"];
                date_pattern?: components["schemas"]["ShareDatePattern"];
                expires_in_seconds?: components["schemas"]["ShareLifetime"];
                max_downloads?: number;
            };
        };
        ShareXConfig: {
            Version: string;
            Name: string;
            DestinationType: string;
            RequestMethod: string;
            RequestURL: string;
            Parameters: {
                [key: string]: string;
            };
            Headers: {
                [key: string]: string;
            };
            Body: string;
            FileFormName: string;
            URL: string;
            ErrorMessage: string;
        };
        AuditActor: {
            type: "user" | "api_key" | "s3_key" | "service_account" | "signed_url" | "system";
            id: string | null;
            name: string;
        };
        AuditEvent: {
            id: string;
            action: string;
            actor: components["schemas"]["AuditActor"];
            resource: {
                type: string;
                id: string | null;
                name: string;
            };
            project_id: string | null;
            metadata: {
                [key: string]: unknown;
            };
            ip: string | null;
            user_agent: string;
            request_id: string;
            created_at: string;
        };
        AuditEventList: {
            data: components["schemas"]["AuditEvent"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        InstanceAuditEventList: {
            data: components["schemas"]["AuditEvent"][];
            next_cursor: components["schemas"]["NextCursor"];
            retention_days: components["schemas"]["AuditRetentionDays"];
            deletion_starts_at: components["schemas"]["AuditDeletionStartsAt"];
            replaced_days: components["schemas"]["AuditReplacedDays"];
        };
        InstanceAuditSettings: {
            retention_days: components["schemas"]["AuditRetentionDays"];
            deletion_starts_at: components["schemas"]["AuditDeletionStartsAt"];
            replaced_days: components["schemas"]["AuditReplacedDays"];
        };
        InstanceAuditSettingsRequest: {
            retention_days: components["schemas"]["AuditRetentionDays"];
        };
        AuditRetentionDays: number;
        AuditReplacedDays: number | null;
        AuditDeletionStartsAt: string | null;
        ModerationState: "unscanned" | "pending" | "clean" | "flagged" | "quarantined" | "error";
        ContentTypePattern: string;
        AbuseReportRequest: {
            url: string;
            category: "child_safety" | "malware" | "phishing" | "copyright" | "personal_data" | "illegal" | "other";
            description: string;
            good_faith: true;
            contact?: {
                name?: string;
                email?: string;
            };
            copyright?: {
                work: string;
                signature: string;
                authorized: true;
            };
        };
        AbuseReportReceipt: {
            reference: string;
            received_at: string;
        };
        CaseStatus: "open" | "quarantined" | "dismissed" | "removed";
        CaseCategory: "child_safety" | "known_hash" | "malware" | "unscannable" | "phishing" | "copyright" | "personal_data" | "illegal" | "other";
        CaseSeverity: "critical" | "high" | "routine";
        CaseReach: {
            members: components["schemas"]["CaseAccess"];
            public_link: components["schemas"]["CaseAccess"];
            signed_links: components["schemas"]["CaseAccess"];
        };
        CaseAccess: "open" | "unchecked" | "awaiting_scan" | "blocked" | "none";
        CaseFile: {
            id: string;
            size: number;
            content_type: string;
            checksum_sha256: string | null;
            checksum_type: "full" | "composite" | "unknown";
            attached: boolean;
            bucket_name: string;
            project_id: string;
            visibility: components["schemas"]["Visibility"] | null;
            state: components["schemas"]["ModerationState"] | null;
        };
        CaseOrganization: {
            id: string;
            name: string;
            slug: string | null;
            suspended: boolean;
        };
        ModerationCase: {
            id: string;
            status: components["schemas"]["CaseStatus"];
            category: components["schemas"]["CaseCategory"];
            severity: components["schemas"]["CaseSeverity"];
            source: "scanner" | "report";
            bucket_id: string;
            key: string;
            file: components["schemas"]["CaseFile"] | null;
            organization: components["schemas"]["CaseOrganization"] | null;
            content: "in_bucket" | "retained" | "deleted" | "not_found";
            content_changed: boolean;
            reach: components["schemas"]["CaseReach"] | null;
            findings: {
                scanner: string;
                label: string;
                found_at: string;
            }[];
            report_count: number;
            legal_hold: boolean;
            retain_until: string | null;
            opened_at: string;
            updated_at: string;
            resolved_at: string | null;
        };
        ModerationCaseList: {
            data: components["schemas"]["ModerationCase"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
        ModerationCaseDetail: {
            id: string;
            status: components["schemas"]["CaseStatus"];
            category: components["schemas"]["CaseCategory"];
            severity: components["schemas"]["CaseSeverity"];
            source: "scanner" | "report";
            bucket_id: string;
            key: string;
            file: components["schemas"]["CaseFile"] | null;
            organization: components["schemas"]["CaseOrganization"] | null;
            content: "in_bucket" | "retained" | "deleted" | "not_found";
            content_changed: boolean;
            reach: components["schemas"]["CaseReach"] | null;
            findings: {
                scanner: string;
                label: string;
                found_at: string;
            }[];
            report_count: number;
            legal_hold: boolean;
            retain_until: string | null;
            opened_at: string;
            updated_at: string;
            resolved_at: string | null;
            storage_key: string | null;
            uploaded_by: components["schemas"]["AuditEvent"] | null;
            reports: components["schemas"]["AbuseReport"][];
            events: components["schemas"]["AuditEvent"][];
        };
        AbuseReport: {
            id: string;
            category: components["schemas"]["CaseCategory"];
            description: string;
            reporter_name: string | null;
            reporter_email: string | null;
            copyright_work: string | null;
            copyright_signature: string | null;
            created_at: string;
        };
        ModerationActionRequest: {
            expected_updated_at: string;
            action: "dismiss" | "quarantine" | "remove" | "suspend_owner" | "place_hold" | "release_hold";
            note: string;
            owner_notice?: string | null;
            disable_accounts: boolean;
        };
        ModerationSummary: {
            open_cases: number;
            held_cases: number;
            quarantined_objects: number;
            waiting_for_scan: number;
            failing_scans: number;
            suspended_organizations: number;
            public_buckets: number;
            public_bucket_organizations: number;
        };
        ModerationPolicy: {
            public_exposure: components["schemas"]["PublicExposure"];
            public_exposure_limit: components["schemas"]["PublicExposure"] | null;
            hash_scan_attestation: components["schemas"]["HashScanAttestation"] | null;
            attestation_permitted: boolean;
            attestation_reason: {
                code: "permitted_by_configuration" | "forbidden_by_configuration";
                detail: string;
            };
            exposure: components["schemas"]["ExposureState"];
            scan_public: boolean;
            scan_private: boolean;
            public_without_scan: "block" | "allow";
            malware_action: "quarantine" | "flag";
            oversize_action: "flag" | "allow";
            allowed_content_types: components["schemas"]["ContentTypePattern"][];
            blocked_content_types: components["schemas"]["ContentTypePattern"][];
            max_object_bytes: number | null;
            retention_days: number;
            updated_at: string;
        };
        ModerationPolicyDryRun: {
            policy: components["schemas"]["ModerationPolicy"];
            public_buckets: {
                before: components["schemas"]["SharingState"];
                after: components["schemas"]["SharingState"];
                buckets: number;
                organizations: number;
                files_opening: number;
                files_closing: number;
            };
            signed_links: {
                before: components["schemas"]["SharingState"];
                after: components["schemas"]["SharingState"];
            };
            previews: {
                before: components["schemas"]["SharingState"];
                after: components["schemas"]["SharingState"];
            };
            attestation: {
                before: components["schemas"]["AttestationEffect"];
                after: components["schemas"]["AttestationEffect"];
            };
        };
        SharingState: "open" | "after_check" | "closed";
        AttestationEffect: "none" | "no_effect" | "in_effect";
        PublicExposure: "allowed" | "requires_hash_scanner" | "disabled";
        ExposureState: {
            public_links: boolean;
            signed_links: boolean;
            reasons: {
                code: "allowed_by_policy" | "disabled_by_policy" | "hash_scanner_ready" | "hash_scanner_missing" | "hash_scanner_unavailable" | "public_scans_off" | "attested";
                detail: string;
            }[];
        };
        HashScanAttestation: {
            service: components["schemas"]["HashScanService"];
            statement: string;
            attested_by: components["schemas"]["AuditActor"];
            attested_at: string;
        };
        HashScanService: "cloudflare_csam";
        UpdateModerationPolicyRequest: {
            expected_updated_at: string;
            public_exposure?: components["schemas"]["PublicExposure"];
            hash_scan_attestation?: {
                service: components["schemas"]["HashScanService"];
                statement: string;
            } | null;
            scan_public?: boolean;
            scan_private?: boolean;
            public_without_scan?: "block" | "allow";
            malware_action?: "quarantine" | "flag";
            oversize_action?: "flag" | "allow";
            allowed_content_types?: components["schemas"]["ContentTypePattern"][];
            blocked_content_types?: components["schemas"]["ContentTypePattern"][];
            max_object_bytes?: number | null;
            retention_days?: number;
        };
        ScannerList: {
            data: {
                name: "clamav" | "hash_list" | "photodna" | "cloudflare_csam";
                status: "ready" | "unavailable" | "not_configured" | "enrollment_required";
                detail: string;
                url: string | null;
            }[];
            next_cursor: components["schemas"]["NextCursor"];
        };
        Suspension: {
            organization_id: string;
            organization_name: string;
            organization_slug: string;
            case_id: string;
            reason: string;
            notice: string | null;
            disabled_accounts: string[];
            created_at: string;
        };
        SuspensionList: {
            data: components["schemas"]["Suspension"][];
            next_cursor: components["schemas"]["NextCursor"];
        };
    };
    responses: {
        Problem: {
            headers: {
                [name: string]: unknown;
            };
            content: {
                "application/problem+json": components["schemas"]["Problem"];
            };
        };
    };
    parameters: {
        Org: string;
        Project: string;
        Bucket: string;
        UserId: string;
        RoleId: string;
        TeamId: string;
        ServiceAccountId: string;
        AccessId: string;
        ApiKeyId: string;
        ShareId: string;
        S3KeyId: string;
        UploadId: string;
        ProviderId: string;
        PasskeyId: string;
        AccountId: string;
        CaseId: string;
        OrganizationId: string;
        ObjectKey: components["schemas"]["ObjectKey"];
        Cursor: string;
        Limit: number;
        ObjectLimit: number;
        AuditAction: string;
        AuditActionPrefix: string;
        AuditActorId: string;
        AuditResourceType: string;
        AuditResourceId: string;
        AuditSince: string;
        AuditUntil: string;
        Range: string;
        CreateOnly: "*";
        ChecksumSha256: components["schemas"]["Sha256"];
        IdempotencyKey: string;
    };
    requestBodies: never;
    headers: {
        IdempotencyReplayed: "true";
    };
    pathItems: never;
}
export type $defs = Record<string, never>;
export interface operations {
    getAuthConfig: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AuthConfig"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    register: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RegisterRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    login: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LoginRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    logout: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    startProviderSignIn: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StartProviderSignInRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProviderDeparture"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    returnFromProvider: {
        parameters: {
            query?: {
                state?: string;
                code?: string;
                iss?: string;
                error?: string;
            };
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            303: {
                headers: {
                    Location?: "/login/continue" | "/account/security";
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    getSignInAttempt: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SignInAttempt"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    dropSignInAttempt: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    connectWithPassword: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["LoginRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    registerWithProvider: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RegisterWithProviderRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    finishSignInWithCode: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SignInCodeRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    startSecondStepWithPasskey: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PasskeyChallenge"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    finishSignInWithPasskey: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PasskeySignInRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    startPasskeySignIn: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PasskeyChallenge"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    previewInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationTokenRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationPreview"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    acceptInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InvitationTokenRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Organization"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    checkRecoveryLink: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RecoveryTokenRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    useRecoveryLink: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UseRecoveryLinkRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    getMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Me"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateMe: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateMeRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["User"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    changePassword: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ChangePasswordRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listMyProviders: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MyProviderList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    connectMyProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    "Set-Cookie"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProviderDeparture"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    disconnectMyProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    getMyTwoStepSignIn: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TwoStepSignIn"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    seeTwoStepNotices: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SeeTwoStepNoticesRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    startAuthenticatorApp: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AuthenticatorAppSetup"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    removeAuthenticatorApp: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SignInMethodRemoved"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    confirmAuthenticatorApp: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ConfirmAuthenticatorAppRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SignInMethodAdded"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createRecoveryCodes: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["NewRecoveryCodes"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    startPasskey: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PasskeyChallenge"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    addPasskey: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AddPasskeyRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PasskeyAdded"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    removePasskey: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                passkey_id: components["parameters"]["PasskeyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SignInMethodRemoved"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    renamePasskey: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                passkey_id: components["parameters"]["PasskeyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RenamePasskeyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Passkey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listSessions: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SessionList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    endOtherSessions: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SessionsEnded"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeSession: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                session_id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listOrganizations: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrganizationList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createOrganization: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateOrganizationRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Organization"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getOrganization: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Organization"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteOrganization: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateOrganization: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateOrganizationRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Organization"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getOrganizationUsage: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrganizationUsage"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateOwnQuota: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateQuotaRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["StorageUse"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listRunningUploads: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RunningUploadList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    endRunningUploads: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["EndRunningUploadsRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["EndedUploads"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listRoles: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RoleList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createRole: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateRoleRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Role"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteRole: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                role_id: components["parameters"]["RoleId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateRole: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                role_id: components["parameters"]["RoleId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateRoleRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Role"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listMembers: {
        parameters: {
            query?: {
                without_two_step?: boolean;
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MemberList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    removeMember: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateMember: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateMemberRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Member"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getMemberAccess: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MemberAccess"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listInvitations: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InvitationList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createInvitation: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateInvitationRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedInvitation"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                invitation_id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listTeams: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createTeam: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateTeamRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateTeam: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateTeamRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Team"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listTeamMembers: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TeamMemberList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    addTeamMember: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    removeTeamMember: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    setTeamLead: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
                user_id: components["parameters"]["UserId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetTeamLeadRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listTeamProjects: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                team_id: components["parameters"]["TeamId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HolderAccessList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getServiceAccountSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    setServiceAccountSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetServiceAccountSettingsRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listKeyNotices: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["KeyNoticeList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    seeKeyNotices: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SeeKeyNoticesRequest"];
            };
        };
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listServiceAccounts: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createServiceAccount: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateServiceAccountRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getServiceAccount: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteServiceAccount: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateServiceAccount: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateServiceAccountRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    disableServiceAccount: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    enableServiceAccount: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listServiceAccountProjects: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HolderAccessList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listServiceAccountKeys: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountKeyList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createServiceAccountKey: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateServiceAccountKeyRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedServiceAccountKey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    rotateServiceAccountKey: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RotateServiceAccountKeyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedServiceAccountKey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeServiceAccountKey: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listServiceAccountS3Keys: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ServiceAccountS3KeyList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createServiceAccountS3Key: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateServiceAccountS3KeyRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedServiceAccountS3Key"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    rotateServiceAccountS3Key: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RotateServiceAccountKeyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedServiceAccountS3Key"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeServiceAccountS3Key: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                service_account_id: components["parameters"]["ServiceAccountId"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listApiKeys: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApiKeyList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createApiKey: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateApiKeyRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedApiKey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeApiKey: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateApiKey: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateApiKeyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ApiKey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    rotateApiKey: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                api_key_id: components["parameters"]["ApiKeyId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["RotateApiKeyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedApiKey"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listS3Keys: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["S3KeyList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createS3Key: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateS3KeyRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedS3Key"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeS3Key: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                s3_key_id: components["parameters"]["S3KeyId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listAuditEvents: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
                action?: components["parameters"]["AuditAction"];
                action_prefix?: components["parameters"]["AuditActionPrefix"];
                actor_id?: components["parameters"]["AuditActorId"];
                project_id?: string;
                resource_type?: components["parameters"]["AuditResourceType"];
                resource_id?: components["parameters"]["AuditResourceId"];
                since?: components["parameters"]["AuditSince"];
                until?: components["parameters"]["AuditUntil"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AuditEventList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getOrganizationShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateOrganizationShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateShareSettingsRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getTwoStepRequirement: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TwoStepRequirement"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    setTwoStepRequirement: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetTwoStepRequirementRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["TwoStepRequirement"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listProjects: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createProject: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateProjectRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Project"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getProject: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Project"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteProject: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateProject: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateProjectRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Project"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getProjectUsage: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectUse"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateProjectQuota: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateQuotaRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectUse"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listProjectAccess: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectAccessList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    giveProjectAccess: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["GiveProjectAccessRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectAccess"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    endProjectAccess: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                access_id: components["parameters"]["AccessId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    changeProjectAccess: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                access_id: components["parameters"]["AccessId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ChangeProjectAccessRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ProjectAccess"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listRestrictedObjects: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["RestrictedObjectList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getProjectShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateProjectShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateShareSettingsRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listShares: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
                search?: string;
                status?: components["schemas"]["ShareStatus"];
                reach?: components["schemas"]["ShareReach"][];
                password_protected?: boolean;
                created_by?: string;
                bucket_id?: string;
                key?: components["schemas"]["ObjectKey"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createShare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateShareRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Share"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getShare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Share"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeShare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateShare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateShareRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Share"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    restoreShare: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                share_id: components["parameters"]["ShareId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Share"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listBuckets: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BucketList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createBucket: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateBucketRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    attachBucket: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AttachBucketRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    testAttachment: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AttachBucketRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AttachmentTest"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    reconnectAttachedBucket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["StorageCredentials"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    syncAttachedBucket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getBucket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteBucket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateBucket: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateBucketRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Bucket"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getBucketDependents: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["BucketDependents"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listObjects: {
        parameters: {
            query?: {
                prefix?: string;
                delimiter?: string;
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["ObjectLimit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ObjectList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteObject: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    getObjectMetadata: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Object"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateObjectMetadata: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateObjectRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Object"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    downloadObject: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: {
                Range?: components["parameters"]["Range"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    ETag?: string;
                    "Accept-Ranges"?: string;
                    "Repr-Digest"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "*/*": string;
                };
            };
            206: {
                headers: {
                    "Content-Range"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "*/*": string;
                };
            };
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            416: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "*/*": string;
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    uploadObject: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: {
                "If-None-Match"?: components["parameters"]["CreateOnly"];
                "X-Checksum-Sha256"?: components["parameters"]["ChecksumSha256"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "*/*": string;
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Object"];
                };
            };
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Object"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    headObject: {
        parameters: {
            query: {
                key: components["parameters"]["ObjectKey"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            304: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
        };
    };
    presignObject: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PresignRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PresignedUrl"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    previewObjects: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["PreviewRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["PreviewList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    uploadShare: {
        parameters: {
            query?: {
                visibility?: components["schemas"]["ShareVisibility"];
                naming?: components["schemas"]["ShareNaming"];
                folder?: components["schemas"]["ShareFolder"];
                date_pattern?: components["schemas"]["ShareDatePattern"];
                filename?: string;
                expires_in_seconds?: components["schemas"]["ShareLifetime"];
                max_downloads?: number;
            };
            header?: {
                "X-Share-Password"?: string;
                "X-Checksum-Sha256"?: components["parameters"]["ChecksumSha256"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "multipart/form-data": {
                    file: string;
                };
                "*/*": string;
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["UploadedShare"];
                    "text/plain": string;
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getBucketShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateBucketShareSettings: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": {
                    share_attached_files?: boolean | null;
                };
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createShareXConfig: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateShareXConfigRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Content-Disposition"?: string;
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ShareXConfig"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listMultipartUploads: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MultipartUploadList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createMultipartUpload: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateMultipartUploadRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MultipartUpload"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getMultipartUpload: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["MultipartUploadDetail"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    abortMultipartUpload: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    uploadPart: {
        parameters: {
            query?: never;
            header?: {
                "X-Checksum-Sha256"?: components["parameters"]["ChecksumSha256"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
                part_number: number;
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "*/*": string;
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["UploadedPart"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    completeMultipartUpload: {
        parameters: {
            query?: never;
            header?: {
                "If-None-Match"?: components["parameters"]["CreateOnly"];
            };
            path: {
                org: components["parameters"]["Org"];
                project: components["parameters"]["Project"];
                bucket: components["parameters"]["Bucket"];
                upload_id: components["parameters"]["UploadId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CompleteMultipartUploadRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Object"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    reportAbuse: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["AbuseReportRequest"];
            };
        };
        responses: {
            202: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AbuseReportReceipt"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    findAccounts: {
        parameters: {
            query: {
                email: string;
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["AccountList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    endAccountSessions: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SessionsEnded"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    resetTwoStepSignIn: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    createRecoveryLink: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedRecoveryLink"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeRecoveryLink: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    setAccountOrganizationLimit: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetOrganizationLimitRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Account"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    setInstanceAdmin: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                account_id: components["parameters"]["AccountId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetInstanceAdminRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Account"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listInstanceInvitations: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceInvitationList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createInstanceInvitation: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateInstanceInvitationRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["CreatedInstanceInvitation"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    revokeInstanceInvitation: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                invitation_id: string;
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    listInstanceAuditEvents: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
                action?: components["parameters"]["AuditAction"];
                action_prefix?: components["parameters"]["AuditActionPrefix"];
                actor_id?: components["parameters"]["AuditActorId"];
                resource_type?: components["parameters"]["AuditResourceType"];
                resource_id?: components["parameters"]["AuditResourceId"];
                since?: components["parameters"]["AuditSince"];
                until?: components["parameters"]["AuditUntil"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceAuditEventList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getInstanceAuditSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceAuditSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    setInstanceAuditSettings: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["InstanceAuditSettingsRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceAuditSettings"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getAuthentication: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["Authentication"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    createIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["CreateIdentityProviderRequest"];
            };
        };
        responses: {
            201: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IdentityProvider"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    testIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["IdentityProviderConnection"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IdentityProviderTest"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IdentityProvider"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    deleteIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
    updateIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateIdentityProviderRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IdentityProvider"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    testSavedIdentityProvider: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                provider_id: components["parameters"]["ProviderId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["IdentityProviderTest"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listOrganizationQuotas: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
                search?: string;
                state?: components["schemas"]["QuotaState"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceOrganizationList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    setOrganizationQuota: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["SetOrganizationQuotaRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["InstanceOrganization"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    recountOrganization: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["OrganizationRecount"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    countRunningUploads: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HeldByUploads"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    endAllRunningUploads: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["HeldByUploads"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getModerationSummary: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationSummary"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listModerationCases: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
                status?: components["schemas"]["CaseStatus"];
                category?: components["schemas"]["CaseCategory"][];
                organization_id?: string;
                legal_hold?: boolean;
                reference?: string;
                sort?: "severity" | "oldest" | "newest";
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationCaseList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getModerationCase: {
        parameters: {
            query?: never;
            header?: never;
            path: {
                case_id: components["parameters"]["CaseId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationCaseDetail"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    actOnModerationCase: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                case_id: components["parameters"]["CaseId"];
            };
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["ModerationActionRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationCaseDetail"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    getModerationPolicy: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationPolicy"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    updateModerationPolicy: {
        parameters: {
            query?: never;
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateModerationPolicyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationPolicy"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    dryRunModerationPolicy: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody: {
            content: {
                "application/json": components["schemas"]["UpdateModerationPolicyRequest"];
            };
        };
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ModerationPolicyDryRun"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listScanners: {
        parameters: {
            query?: never;
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["ScannerList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    listSuspensions: {
        parameters: {
            query?: {
                cursor?: components["parameters"]["Cursor"];
                limit?: components["parameters"]["Limit"];
            };
            header?: never;
            path?: never;
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            200: {
                headers: {
                    [name: string]: unknown;
                };
                content: {
                    "application/json": components["schemas"]["SuspensionList"];
                };
            };
            default: components["responses"]["Problem"];
        };
    };
    liftSuspension: {
        parameters: {
            query: {
                expected_created_at: string;
            };
            header?: {
                "Idempotency-Key"?: components["parameters"]["IdempotencyKey"];
            };
            path: {
                organization_id: components["parameters"]["OrganizationId"];
            };
            cookie?: never;
        };
        requestBody?: never;
        responses: {
            204: {
                headers: {
                    "Idempotency-Replayed": components["headers"]["IdempotencyReplayed"];
                    [name: string]: unknown;
                };
                content?: never;
            };
            default: components["responses"]["Problem"];
        };
    };
}
