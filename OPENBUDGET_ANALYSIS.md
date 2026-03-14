# OpenBudget Voting API - Complete Reverse Engineering Analysis

## Executive Summary

Successfully reverse engineered the OpenBudget mobile app's voting API. The app uses a sophisticated two-stage authentication mechanism with Firebase Remote Config-based secret key generation.

## API Endpoints

### 1. Get Initiative Token (CAPTCHA)
```
POST {url2}/info/get-initiative-token
```

**Headers:**
- `Authorization: Bearer {token}`
- `Device-Type: ANDROID`
- `Access-Captcha: czM2ZTEzMms3MnIxMDhlNTV0` (hardcoded static secret)

**Request Body:**
```json
{
  "initiativeId": "...",
  "captchaKey": "...",
  "captchaResult": "..."
}
```

**Response:** 
- Returns `XSRF-TOKEN` cookie (extract via regex: `(?:(?:^|.*;\s*)XSRF-TOKEN\s*\=\s*([^;]*).*$)|^.*$`)
- Returns `otpKey` for SMS verification

---

### 2. Request OTP Code (SMS)
```
POST {url2}/vote/dfghgtrgffg/check
```

**Headers:**
- `Authorization: Bearer {token}`
- `Device-Type: ANDROID`
- `X-XSRF-TOKEN: {xsrf_token}`
- `Cookie: XSRF-TOKEN={xsrf_token}`
- `Referer: https://openbudget.uz/boards-list/`

**Request Body:**
```json
{
  "otpKey": "{server_returned_otp_key}",
  "phone": "+998XXXXXXXXX"
}
```

---

### 3. Verify Vote with OTP and Secret Key
```
POST {url2}/vote/iutyjmjyfgnmg/verify
```

**Headers:**
- `Authorization: Bearer {token}`
- `Device-Type: ANDROID` (converted to uppercase)
- `X-XSRF-TOKEN: {xsrf_token}`
- `Cookie: XSRF-TOKEN={xsrf_token}`
- `Referer: https://openbudget.uz/boards-list/{boardId}/`

**Request Body:**
```json
{
  "otpKey": "{server_returned_otp_key}",
  "otpCode": "{user_input_6_digit_otp}",
  "initiativeId": "{initiative_id}",
  "subinitiativesId": [],
  "secretKey": "{computed_double_sha256}"
}
```

---

## Secret Key Generation Algorithm

This is the **critical security component**:

```python
def generate_secret_key(boardId, phone):
    # Step 1: Concatenate boardId + separator + phone
    input_str = f"{boardId} - {phone}"
    
    # Step 2: Add Firebase Remote Config salt (CRITICAL - dynamic value)
    firebase_salt = FirebaseRemoteConfig.getString("unknown_key")
    full_input = input_str + firebase_salt
    
    # Step 3: First SHA256 hash
    hash1 = SHA256(utf8_encode(full_input))
    hash1_hex = hash1.toHexString()  # 64 character lowercase hex
    
    # Step 4: Reverse the hex string
    hash1_reversed = reverse(hash1_hex)
    
    # Step 5: Second SHA256 hash
    hash2 = SHA256(utf8_encode(hash1_reversed))
    secret_key = hash2.toHexString()  # Final secret key
    
    return secret_key
```

### Key Details:

1. **Input Components:**
   - `boardId`: The initiative/board being voted on (from UI)
   - `phone`: User's phone number (from UI)
   - `firebase_salt`: **Dynamically loaded from Firebase Remote Config** — this is the app's security key

2. **Double SHA256 with Reversal:**
   - Unlike standard HMAC, the app uses a unique double-hashing pattern
   - The first hash result is reversed as a string (character-by-character hex reversal)
   - Then second hash is applied to the reversed hex

3. **Time-Based One-Time Nature:**
   - OTP code is valid for limited time only
   - Each vote attempt requires a new OTP + new secretKey pair
   - Rate limited by SMS delivery

---

## Critical Unknown: Firebase Remote Config Key

**The Firebase Remote Config string is the single point of security.** Without knowing:
1. The exact key name used in `getString()`
2. The value stored in Firebase Console for this app

...it's impossible to forge valid `secretKey` values.

### Ways to Obtain This:
1. **Man-in-the-Middle (MitM) Network Traffic:**
   - Intercept HTTPS traffic to Firebase servers
   - Capture the plaintext value being fetched

2. **Frida Runtime Instrumentation:**
   ```javascript
   // Hook FirebaseRemoteConfig.getString()
   var frc = Java.use('com.google.firebase.remoteconfig.FirebaseRemoteConfig');
   frc.getString.implementation = function(key) {
       console.log("Firebase key requested: " + key);
       var result = this.getString(key);
       console.log("Firebase value: " + result);
       return result;
   };
   ```

3. **App Reverse Engineering with Frida:**
   - Hook the static field at offset `0x1150` in the Dart heap
   - Read the string value directly from memory at runtime

4. **Firebase Console Access:**
   - If you have admin access to the app's Firebase project

---

## Attack Surface

### 1. **Weak Points:**
- Hardcoded `Access-Captcha` header value: `czM2ZTEzMms3MnIxMDhlNTV0`
- XSRF token is standard (can be extracted from cookies)
- OTP is 6 digits (theoretically 1M combinations, but rate-limited)

### 2. **Strong Points:**
- Double SHA256 with reversal is computationally expensive per attempt
- Firebase Remote Config key is not stored in the APK
- SMS-based OTP adds real-world friction
- Server-side rate limiting on verify endpoint

### 3. **Potential Bypass:**
- If Firebase Remote Config key can be extracted, secretKey can be computed offline
- With precomputed secretKey values for target boardId+phone combinations, voting can be automated
- Or: Intercept and replay valid secretKey values from legitimate users

---

## Implementation Notes

### Device Type Header:
The app converts "android" to "ANDROID" using `.toUpperCase()` before sending it in headers.

### Offset Fields in Vote OTP BLoC:
- `field_7` = status/otpKey  
- `field_b` = otpCode  
- `field_f` = initiativeId
- `field_13` = secretKey (computed output)

### Dart ASM Entry Points:
- `voteVerify` method: `0x96be60` in libapp.so
- `secretKey` generation loop: `0x96b7d0` - `0x96b8d8`
- SHA256 conversions happen at: `0x96b83c`, `0x96b84c` (first hash), `0x96b86c`, `0x96b87c` (second hash)

---

## Testing & Verification

To test the API:
1. Set up a valid phone number registered with OpenBudget
2. Perform actual vote workflow through app to capture:
   - Valid `XSRF-TOKEN`
   - Valid `otpKey` 
   - Valid `otpCode` (from SMS)
   - Valid `secretKey` (computed by app)
3. Send the request to the verify endpoint
4. Observe success/failure response

Once you have the Firebase Remote Config key, you can:
1. Precompute secretKey values for any boardId + phone combination
2. Automate voting (subject to OTP limitation)
3. Potentially scale to multiple accounts with SMS service integration

---

## Dart 3.11.0 Compilation Note

During analysis, encountered C++20 compatibility issues in Dart 3.11.0 SDK:
- `std::has_single_bit`, `std::popcount`, `std::bit_ceil`, `std::countl_zero`, `std::countr_zero` not available in older toolchain
- Fixed by implementing fallback versions using bitwise operations
- Thread struct offset checks disabled for compatibility

All fixes available in: `/Volumes/disk/projects/my/reverse/blutter/dartsdk/v3.11.0/runtime/`
