package id.minierp.mobile.core.network

import com.google.gson.JsonObject
import id.minierp.mobile.core.model.*
import retrofit2.http.*

interface LogisticsApi {
    @POST("api/v1/auth/logout") suspend fun logout(): retrofit2.Response<Unit>

    @POST("api/v1/me/password")
    suspend fun changePassword(@Body body: Map<String, String>): retrofit2.Response<Unit>

    @GET("api/v1/me") suspend fun me(): ApiResponse<Principal>

    @POST("api/v1/auth/login")
    suspend fun login(@Body body: Map<String, String>): ApiResponse<Session>

    @POST("api/v1/auth/otp/request")
    suspend fun requestOTP(@Body body: Map<String, String>): ApiResponse<OTPResponse>

    @POST("api/v1/auth/otp/verify")
    suspend fun verifyOTP(@Body body: Map<String, String>): ApiResponse<Session>

    @GET("api/v1/items")
    suspend fun items(
        @Query("page") page: Int = 1,
        @Query("per_page") perPage: Int = 100,
        @Query("active") active: Boolean = true,
    ): ApiResponse<List<Item>>

    @GET("api/v1/expeditions")
    suspend fun expeditions(
        @Query("page") page: Int = 1,
        @Query("per_page") perPage: Int = 100,
    ): ApiResponse<List<Expedition>>

    @GET("api/v1/visits")
    suspend fun visits(
        @Query("q") query: String = "",
        @Query("page") page: Int = 1,
        @Query("status") status: String? = null,
        @Query("sort_by") sortBy: String = "created_at",
        @Query("order") order: String = "desc",
    ): ApiResponse<List<Visit>>

    @GET("api/v1/visits/{id}") suspend fun visit(@Path("id") id: String): ApiResponse<Visit>

    @POST("api/v1/visits")
    suspend fun register(@Body body: Map<String, @JvmSuppressWildcards Any>): ApiResponse<Visit>

    @POST("api/v1/visits/{id}/{action}")
    suspend fun action(
        @Path("id") id: String,
        @Path("action") action: String,
        @Body body: Map<String, @JvmSuppressWildcards Any>,
    ): ApiResponse<JsonObject>

    @PATCH("api/v1/visits/{id}/loads/{load}")
    suspend fun revise(
        @Path("id") id: String,
        @Path("load") load: Long,
        @Body body: Map<String, @JvmSuppressWildcards Any>,
    ): ApiResponse<Visit>
}
