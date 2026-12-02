/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export interface ControllerCreatedResponse {
    'id': number;
}

export interface ControllerUserProfileResponse {
    /** @example "jane.doe@example.com" */
    'email': string;
    /** @example "My Nice Username" */
    'username': string;
}

export interface ModelAPIKey {
    'allowedOrigins': string;
    'name': string;
}

export interface ModelCreateProjectRequest {
    /**
   * @minLength 3
   * @maxLength 100
   * @example "name"
   */
    'name': string;
}

export interface ModelProject {
    'apiKeys': ModelAPIKey[];
    'name': string;
    'updatedAt': string;
}

export interface ModelUpdateProjectRequest {
    /**
   * @minLength 3
   * @maxLength 250
   * @example "name"
   */
    'name'?: string;
}
